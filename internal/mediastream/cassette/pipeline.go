package cassette

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"seanime/internal/security"
	"seanime/internal/util"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/samber/lo"
)

// PipelineKind distinguishes video from audio pipelines
type PipelineKind int

const (
	VideoKind PipelineKind = iota
	AudioKind
)

func (k PipelineKind) String() string {
	if k == VideoKind {
		return "video"
	}
	return "audio"
}

const (
	segmentTimeout        = 30 * time.Second
	maxEncodersPerRequest = 3
)

var (
	errPipelineStopped = errors.New("encoding was stopped")
	errKeyframePending = errors.New("its keyframes are still being extracted")
	errNotProduced     = errors.New("the encoder ended without producing it")
)

// head represents an ffmpeg process encoding segments
type head struct {
	segment  int32 // Current segment (updated as ffmpeg writes segments).
	end      int32 // First segment NOT included in this head's work.
	inactive bool
	failure  error
	stop     context.CancelFunc
	done     chan struct{}
}

// Pipeline manages a single encode stream
type Pipeline struct {
	kind     PipelineKind
	label    string // e.g. "video (720p)" or "audio 0"
	session  *Session
	segments *SegmentTable
	velocity *VelocityEstimator

	headsMu sync.RWMutex
	heads   []*head
	run     context.Context
	stopRun context.CancelFunc

	settings *Settings
	governor *Governor
	logger   *zerolog.Logger

	ctx    context.Context
	cancel context.CancelFunc

	// buildArgs is the strategy function that produces the quality-specific
	// part of the ffmpeg command line.
	buildArgs func(segmentTimes string) []string

	// outPathFmt returns the output path pattern for a given encoder ID.
	outPathFmt func(encoderID int) string
}

// PipelineConfig configures a new pipeline
type PipelineConfig struct {
	Kind       PipelineKind
	Label      string
	Session    *Session
	Settings   *Settings
	Governor   *Governor
	Logger     *zerolog.Logger
	BuildArgs  func(segmentTimes string) []string
	OutPathFmt func(encoderID int) string
}

// NewPipeline creates a pipeline and initializes its segment table
func NewPipeline(cfg PipelineConfig) *Pipeline {
	ctx, cancel := context.WithCancel(context.Background())
	run, stopRun := context.WithCancel(ctx)

	length, isDone := cfg.Session.Keyframes.Length()
	segments := NewSegmentTable(length)

	p := &Pipeline{
		kind:       cfg.Kind,
		label:      cfg.Label,
		session:    cfg.Session,
		segments:   segments,
		velocity:   NewVelocityEstimator(30 * time.Second),
		run:        run,
		stopRun:    stopRun,
		settings:   cfg.Settings,
		governor:   cfg.Governor,
		logger:     cfg.Logger,
		ctx:        ctx,
		cancel:     cancel,
		buildArgs:  cfg.BuildArgs,
		outPathFmt: cfg.OutPathFmt,
	}

	if !isDone {
		cfg.Session.Keyframes.AddListener(func(keyframes []float64) {
			segments.Grow(len(keyframes))
		})
	}

	return p
}

// GetIndex generates an hls variant playlist for this pipeline's segments
func (p *Pipeline) GetIndex(token string) (string, error) {
	return GenerateVariantPlaylist(
		p.session.Keyframes,
		float64(p.session.Info.Duration),
		token,
	), nil
}

// GetSegment blocks until the requested segment is ready and returns the path
// to the .ts file on disk
func (p *Pipeline) GetSegment(ctx context.Context, seg int32) (string, error) {
	if seg < 0 || seg >= int32(p.segments.Len()) {
		return "", fmt.Errorf("cassette: %s has no segment %d", p.label, seg)
	}

	// Record for velocity tracking
	p.velocity.Record(seg)

	// if the user jumped far, kill all distant heads
	// immediately so we don't waste resources
	if p.velocity.DetectSeek(50) {
		p.stopHeads(func(h *head) bool { return abs32(h.segment-seg) > 50 })
	}

	run := p.currentRun()
	if err := p.awaitSegment(ctx, run, seg); err != nil {
		return "", fmt.Errorf("cassette: %s segment %d not ready: %w", p.label, seg, err)
	}

	p.prefetch(run, seg)
	return p.segmentPath(seg), nil
}

func (p *Pipeline) currentRun() context.Context {
	p.headsMu.RLock()
	defer p.headsMu.RUnlock()
	return p.run
}

func (p *Pipeline) awaitSegment(ctx, run context.Context, seg int32) error {
	ctx, cancel := context.WithTimeout(ctx, segmentTimeout)
	defer cancel()
	defer context.AfterFunc(run, cancel)()

	for range maxEncodersPerRequest {
		if p.segments.IsReady(seg) {
			return nil
		}
		encoder, err := p.encoderFor(ctx, run, seg)
		if err != nil {
			return err
		}
		if encoder == nil {
			continue
		}
		select {
		case <-p.segments.Ready(seg):
			return nil
		case <-encoder.done:
			if encoder.failure != nil {
				return encoder.failure
			}
		case <-ctx.Done():
			if run.Err() != nil {
				return errPipelineStopped
			}
			return ctx.Err()
		}
	}

	if p.segments.IsReady(seg) {
		return nil
	}
	return errNotProduced
}

func (p *Pipeline) encoderFor(ctx, run context.Context, seg int32) (*head, error) {
	p.headsMu.RLock()
	nearest, distance := p.nearestHead(seg)
	p.headsMu.RUnlock()

	// todo: improve
	if nearest != nil && distance <= 60 {
		return nearest, nil
	}
	return p.runHead(ctx, run, seg)
}

// segmentPath returns the path for a ready segment
func (p *Pipeline) segmentPath(seg int32) string {
	return fmt.Sprintf(filepath.ToSlash(p.outPathFmt(p.segments.EncoderID(seg))), seg)
}

// Stop ends all encoding and waits for the ffmpeg processes to exit. Finished
// segments stay available and a later request starts encoding again.
func (p *Pipeline) Stop() {
	p.headsMu.Lock()
	p.stopRun()
	p.run, p.stopRun = context.WithCancel(p.ctx)
	heads := slices.Clone(p.heads)
	for _, h := range heads {
		h.inactive = true
	}
	p.headsMu.Unlock()

	for _, h := range heads {
		<-h.done
	}
}

// Close stops the pipeline for good.
func (p *Pipeline) Close() {
	p.cancel()
	p.Stop()
}

func (p *Pipeline) stopHeads(matches func(*head) bool) {
	p.headsMu.Lock()
	defer p.headsMu.Unlock()
	for id, h := range p.heads {
		if h.inactive || !matches(h) {
			continue
		}
		p.logger.Trace().Str("pipeline", p.label).Int("eid", id).Int32("at", h.segment).Msg("cassette: stopping encoder head")
		h.inactive = true
		h.stop()
	}
}

// encoder head management

// nearestHead returns the active head that will reach seg first and how many
// seconds of video separate them
func (p *Pipeline) nearestHead(seg int32) (nearest *head, distance float64) {
	t := p.session.Keyframes.Get(seg)
	distance = math.Inf(1)
	for _, h := range p.heads {
		if h.inactive || h.segment > seg || seg >= h.end {
			continue
		}
		if d := t - p.session.Keyframes.Get(h.segment); d < distance {
			nearest, distance = h, d
		}
	}
	return nearest, distance
}

// prefetch speculatively spawns an encoder by using VelocityEstimator
func (p *Pipeline) prefetch(run context.Context, current int32) {
	// Audio is cheap to encode on demand, skip prefetch
	if p.kind == AudioKind {
		return
	}

	lookAhead := p.velocity.LookAhead(5) // base 5 segments, scales up
	length := int32(p.segments.Len())

	p.headsMu.RLock()
	defer p.headsMu.RUnlock()

	for i := current + 1; i <= min(current+lookAhead, length-1); i++ {
		if p.segments.IsReady(i) {
			continue
		}
		if _, d := p.nearestHead(i); d < 60+5*float64(i-current) {
			continue
		}
		go func(s int32) { _, _ = p.runHead(run, run, s) }(i)
		return // only one speculative head per request
	}
}

// runHead launches an ffmpeg process from [start, end).
// it acquires a slot from the governor.
func (p *Pipeline) runHead(ctx, run context.Context, start int32) (*head, error) {
	length, isDone := p.session.Keyframes.Length()
	end := min(start+100, length)
	// keep a 2-segment padding when keyframes are still arriving so we
	// never reference a keyframe that hasn't been extracted yet.
	if !isDone {
		end -= 2
	}

	// shrink range to stop at the first already-ready segment.
	for i := start; i < end; i++ {
		if p.segments.IsReady(i) {
			end = i
			break
		}
	}
	if start >= end {
		if p.segments.IsReady(start) {
			return nil, nil
		}
		return nil, errKeyframePending
	}

	// See transcoder/stream.go: the ffmpeg path arrives from settings, so it is
	// validated before it is spawned.
	ffmpegPath, err := security.ValidateExecutablePath(p.settings.FfmpegPath)
	if err != nil {
		return nil, fmt.Errorf("refusing to run ffmpeg: %w", err)
	}

	// acquire a slot from the governor
	release, err := p.governor.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("governor denied slot: %w", err)
	}

	p.headsMu.Lock()
	defer p.headsMu.Unlock()
	if run.Err() != nil {
		release()
		return nil, errPipelineStopped
	}
	encoderID := len(p.heads)

	// build ffmpeg arguments
	startSeg := start
	startRef := float64(0)
	if start != 0 {
		startSeg = start - 1
		if p.kind == AudioKind {
			// audio needs pre-context to avoid ~100ms of silence at segment
			// boundaries
			startRef = p.session.Keyframes.Get(startSeg)
		} else {
			// video: nudge seek point past the keyframe to prevent ffmpeg from
			// accidentally landing on the prior keyframe
			if startSeg+1 == length {
				startRef = (p.session.Keyframes.Get(startSeg) + float64(p.session.Info.Duration)) / 2
			} else {
				startRef = (p.session.Keyframes.Get(startSeg) + p.session.Keyframes.Get(startSeg+1)) / 2
			}
		}
	}

	endPad := int32(1)
	if end == length {
		endPad = 0
	}

	// We must include the "start" keyframe as a boundary so ffmpeg spits out
	// the pre-segment (which we discard) as a separate file
	firstBoundary := start + 1
	if start != 0 {
		firstBoundary = start
	}

	segmentTimes := p.session.Keyframes.Slice(firstBoundary, end+endPad)
	if len(segmentTimes) == 0 {
		segmentTimes = []float64{9_999_999}
	}

	outPath := p.outPathFmt(encoderID)
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		release()
		return nil, err
	}

	args := []string{"-nostats", "-hide_banner", "-loglevel", "warning"}
	args = append(args, p.settings.HwAccel.DecodeFlags...)

	if startRef != 0 {
		if p.kind == VideoKind {
			// -noaccurate_seek gives faster seeks for video and is required
			// for correct segment boundary behaviour in transmux mode
			args = append(args, "-noaccurate_seek")
		}
		args = append(args, "-ss", fmt.Sprintf("%.6f", startRef))
	}

	if end+1 < length {
		endRef := p.session.Keyframes.Get(end + 1)
		// compensate for the offset between the requested -ss and the actual
		// keyframe that ffmpeg landed on
		endRef += startRef - p.session.Keyframes.Get(startSeg)
		args = append(args, "-to", fmt.Sprintf("%.6f", endRef))
	}

	args = append(args,
		"-sn", "-dn",
		"-i", p.session.Path,
		"-map_metadata", "-1", // ?
		"-map_chapters", "-1", // ?
		"-start_at_zero",
		"-copyts",
		"-muxdelay", "0",
	)

	segStr := toSegmentStr(segmentTimes)
	args = append(args, p.buildArgs(segStr)...)

	// Compute segment_times relative to -ss start.
	relTimes := lo.Map(segmentTimes, func(t float64, _ int) float64 {
		return t - p.session.Keyframes.Get(startSeg)
	})

	args = append(args,
		"-f", "segment",
		"-segment_time_delta", "0.05",
		"-segment_format", "mpegts",
		"-segment_times", toSegmentStr(relTimes),
		"-segment_list_type", "flat",
		"-segment_list", "pipe:1",
		"-segment_start_number", fmt.Sprint(startSeg),
		outPath,
	)

	p.logger.Trace().Str("pipeline", p.label).Int("eid", encoderID).
		Int32("start", start).Int32("end", end).
		Msgf("cassette: spawning ffmpeg")

	headCtx, stop := context.WithCancel(run)
	cmd := util.NewCmdCtx(headCtx, ffmpegPath, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		stop()
		release()
		return nil, err
	}

	h := &head{segment: start, end: end, stop: stop, done: make(chan struct{})}
	p.heads = append(p.heads, h)

	go func() {
		defer close(h.done)
		defer release()
		defer stop()
		p.recordSegments(h, encoderID, start, stdout)
		_, _ = io.Copy(io.Discard, stdout)
		p.retireHead(h, encoderID, cmd.Wait(), stderr.String())
	}()

	return h, nil
}

// recordSegments reads the segment list ffmpeg writes to stdout, one line per
// finished segment, and marks those segments as ready.
func (p *Pipeline) recordSegments(h *head, encoderID int, start int32, stdout io.Reader) {
	scanner := bufio.NewScanner(stdout)
	format := filepath.Base(p.outPathFmt(encoderID))

	for scanner.Scan() {
		var seg int32
		if _, err := fmt.Sscanf(scanner.Text(), format, &seg); err != nil {
			continue
		}
		if seg < start {
			continue // pre-segment produced by -ss padding, discard
		}
		if !p.recordSegment(h, encoderID, seg) {
			h.stop()
			return
		}
		if seg == h.end-1 {
			return // range complete, ffmpeg will finish naturally
		}
	}
}

func (p *Pipeline) recordSegment(h *head, encoderID int, seg int32) (hasMoreToEncode bool) {
	p.headsMu.Lock()
	defer p.headsMu.Unlock()
	if h.inactive || p.segments.IsReady(seg) {
		h.inactive = true
		return false
	}
	h.segment = seg
	p.segments.MarkReady(seg, encoderID)
	if seg == h.end-1 {
		return true
	}
	h.inactive = p.segments.IsReady(seg + 1)
	return !h.inactive
}

// retireHead records how an ffmpeg process ended. If a hardware acceleration
// failure is detected, it logs actionable guidance.
func (p *Pipeline) retireHead(h *head, encoderID int, err error, stderr string) {
	if len(p.settings.HwAccel.DecodeFlags) > 0 && DetectHwAccelFailure(stderr) {
		p.logger.Warn().Int("eid", encoderID).
			Str("hwaccel", FormatHwAccelSummary(p.settings.HwAccel)).
			Msg("cassette: hardware acceleration failed, consider switching to CPU or a different backend")
	}

	p.headsMu.Lock()
	defer p.headsMu.Unlock()
	stopped := h.inactive
	h.inactive = true

	switch {
	case stopped:
		p.logger.Trace().Int("eid", encoderID).Str("pipeline", p.label).Msg("cassette: ffmpeg process stopped")
	case err != nil:
		h.failure = fmt.Errorf("ffmpeg failed: %w", err)
		p.logger.Error().Int("eid", encoderID).
			Err(fmt.Errorf("%w: %s", err, stderr)).
			Msg("cassette: ffmpeg process failed")
	default:
		p.logger.Trace().Int("eid", encoderID).Str("pipeline", p.label).
			Msg("cassette: ffmpeg process exited cleanly")
	}
}

// helpers

func toSegmentStr(times []float64) string {
	parts := make([]string, len(times))
	for i, t := range times {
		parts[i] = fmt.Sprintf("%.6f", t)
	}
	return strings.Join(parts, ",")
}
