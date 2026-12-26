package cassette

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"seanime/internal/mediastream/videofile"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

const (
	fakeFfmpegEnv      = "CASSETTE_FAKE_FFMPEG"
	fakeFfmpegDelayEnv = "CASSETTE_FAKE_FFMPEG_DELAY"
	fakeFfmpegPidsEnv  = "CASSETTE_FAKE_FFMPEG_PIDS"
	testVideoPath      = "/library/episode.mkv"
)

func TestMain(m *testing.M) {
	switch os.Getenv(fakeFfmpegEnv) {
	case "":
		os.Exit(m.Run())
	case "broken":
		os.Exit(1)
	default:
		runFakeFfmpeg(os.Args[1:])
	}
}

func runFakeFfmpeg(args []string) {
	option := func(name string) string { return args[slices.Index(args, name)+1] }
	delay, _ := time.ParseDuration(os.Getenv(fakeFfmpegDelayEnv))
	number, _ := strconv.Atoi(option("-segment_start_number"))
	boundaries := strings.Count(option("-segment_times"), ",") + 1
	startsMidSegment := slices.Contains(args, "-ss")
	if pids := os.Getenv(fakeFfmpegPidsEnv); pids != "" {
		_ = os.WriteFile(filepath.Join(pids, strconv.Itoa(os.Getpid())), nil, 0600)
	}

	quit := make(chan struct{})
	go func() {
		if key, _ := bufio.NewReader(os.Stdin).ReadByte(); key == 'q' {
			close(quit)
		}
	}()

	for i := range boundaries + 1 {
		path := fmt.Sprintf(args[len(args)-1], number)
		file, err := os.Create(path)
		if err != nil {
			os.Exit(1)
		}
		_, _ = file.WriteString("cut")
		select {
		case <-quit:
			_ = file.Close()
			fmt.Println(filepath.Base(path))
			os.Exit(0)
		case <-time.After(delay):
		}
		if i > 0 || !startsMidSegment {
			_, _ = file.WriteAt([]byte(completeSegment(int32(number))), 0)
		}
		_ = file.Close()
		fmt.Println(filepath.Base(path))
		number++
	}
	os.Exit(0)
}

func completeSegment(number int32) string { return fmt.Sprintf("segment %d", number) }

type encoderRig struct {
	session *Session
	tracker *ClientTracker
	pids    string
}

func newEncoderRig(t *testing.T, segments int, delay time.Duration) *encoderRig {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	pids := t.TempDir()
	t.Setenv(fakeFfmpegEnv, "working")
	t.Setenv(fakeFfmpegDelayEnv, delay.String())
	t.Setenv(fakeFfmpegPidsEnv, pids)

	logger := zerolog.Nop()
	keyframes := &KeyframeIndex{IsDone: true}
	for i := range segments {
		keyframes.Keyframes = append(keyframes.Keyframes, float64(i)*2)
	}
	settings := &Settings{StreamDir: t.TempDir(), FfmpegPath: executable, HwAccel: cpuProfile("ultrafast")}
	session := &Session{
		Path:      testVideoPath,
		Out:       filepath.Join(settings.StreamDir, "hash"),
		Keyframes: keyframes,
		Info: &videofile.MediaInfo{
			Duration: float32(segments) * 2,
			Video:    &videofile.Video{Width: 1920, Height: 1080, Bitrate: 8_000_000},
			Audios:   []videofile.Audio{{Index: 0, Codec: "opus", Channels: 2}, {Index: 1, Codec: "flac", Channels: 2}},
		},
		videos:   make(map[Quality]*Pipeline),
		audios:   make(map[int32]*Pipeline),
		settings: settings,
		governor: NewGovernor(8, false, &logger),
		logger:   &logger,
	}
	rig := &encoderRig{session: session, tracker: newIdleTracker(session, &logger), pids: pids}
	t.Cleanup(session.Destroy)
	return rig
}

func newIdleTracker(session *Session, logger *zerolog.Logger) *ClientTracker {
	cassette := &Cassette{logger: logger}
	cassette.sessions.Store(session.Path, session)
	return &ClientTracker{clients: map[string]ClientInfo{}, cassette: cassette, logger: logger, killCh: make(chan struct{})}
}

func (r *encoderRig) requireCompleteVideo(t *testing.T, quality Quality, segment int32) {
	t.Helper()
	path, err := r.session.GetVideoSegment(t.Context(), quality, segment)
	require.NoError(t, err)
	requireComplete(t, path, segment)
}

func (r *encoderRig) requireCompleteAudio(t *testing.T, track, segment int32) {
	t.Helper()
	path, err := r.session.GetAudioSegment(t.Context(), track, segment)
	require.NoError(t, err)
	requireComplete(t, path, segment)
}

func requireComplete(t *testing.T, path string, segment int32) {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, completeSegment(segment), string(content), "segment %d was served before it was finished", segment)
}

func (r *encoderRig) runningEncoders(t *testing.T) (running []string) {
	t.Helper()
	entries, err := os.ReadDir(r.pids)
	require.NoError(t, err)
	for _, entry := range entries {
		status, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "stat"))
		if err == nil && !strings.Contains(string(status), ") Z ") {
			running = append(running, entry.Name())
		}
	}
	return running
}

func TestSegmentsAreCompleteAfterReturningToAQuality(t *testing.T) {
	rig := newEncoderRig(t, 30, 30*time.Millisecond)
	for range 4 {
		rig.requireCompleteVideo(t, Original, 0)
		rig.requireCompleteVideo(t, P360, 0)
		time.Sleep(100 * time.Millisecond)
		require.True(t, rig.tracker.killQualityIfDead(testVideoPath, Original))
		for segment := range int32(12) {
			rig.requireCompleteVideo(t, Original, segment)
		}
		require.True(t, rig.tracker.killQualityIfDead(testVideoPath, Original))
	}
}

func TestSegmentBeforeASeekIsEncodedAfterReturningToAQuality(t *testing.T) {
	rig := newEncoderRig(t, 30, 10*time.Millisecond)
	rig.requireCompleteVideo(t, Original, 8)
	require.True(t, rig.tracker.killQualityIfDead(testVideoPath, Original))
	rig.requireCompleteVideo(t, Original, 0)
	rig.requireCompleteVideo(t, Original, 7)
}

func TestSegmentsAreCompleteAfterReturningToAnAudioTrack(t *testing.T) {
	rig := newEncoderRig(t, 30, 30*time.Millisecond)
	rig.requireCompleteAudio(t, 0, 0)
	time.Sleep(100 * time.Millisecond)
	require.True(t, rig.tracker.killAudioIfDead(testVideoPath, 0))
	for segment := range int32(12) {
		rig.requireCompleteAudio(t, 0, segment)
	}
}

func TestSegmentsAreEncodedAfterReturningToAFile(t *testing.T) {
	rig := newEncoderRig(t, 30, 10*time.Millisecond)
	rig.requireCompleteVideo(t, Original, 0)
	rig.requireCompleteAudio(t, 0, 0)
	require.True(t, rig.tracker.killSessionIfDead(testVideoPath))
	rig.requireCompleteVideo(t, Original, 20)
	rig.requireCompleteAudio(t, 0, 20)
}

func TestSegmentsAreCompleteUnderSeeksAndCleanups(t *testing.T) {
	rig := newEncoderRig(t, 200, 5*time.Millisecond)
	var cleanups sync.WaitGroup
	cleanups.Go(func() {
		for range 25 {
			time.Sleep(20 * time.Millisecond)
			rig.tracker.killQualityIfDead(testVideoPath, Original)
		}
	})
	for _, segment := range []int32{0, 1, 2, 120, 121, 3, 4, 180, 60, 61, 199, 5, 122, 0} {
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		for {
			path, err := rig.session.GetVideoSegment(ctx, Original, segment)
			if err == nil {
				requireComplete(t, path, segment)
				break
			}
			require.NoError(t, ctx.Err(), "segment %d was never encoded", segment)
		}
		cancel()
	}
	cleanups.Wait()
}

func TestSeekDoesNotFailARequestThatIsWaiting(t *testing.T) {
	rig := newEncoderRig(t, 200, 40*time.Millisecond)
	rig.requireCompleteVideo(t, Original, 0)
	waiting := make(chan error, 1)
	go func() {
		_, err := rig.session.GetVideoSegment(t.Context(), Original, 5)
		waiting <- err
	}()
	time.Sleep(30 * time.Millisecond)
	rig.requireCompleteVideo(t, Original, 150)
	select {
	case err := <-waiting:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("the waiting request was forgotten when its encoder was stopped")
	}
}

func TestAFailingEncoderIsReportedWithoutWaitingForTheTimeout(t *testing.T) {
	rig := newEncoderRig(t, 30, 0)
	t.Setenv(fakeFfmpegEnv, "broken")
	started := time.Now()
	_, err := rig.session.GetVideoSegment(t.Context(), Original, 3)
	require.Error(t, err)
	require.Less(t, time.Since(started), 10*time.Second)
}

func TestNoEncoderIsLeftRunningAfterDestroy(t *testing.T) {
	if _, err := os.Stat("/proc/self/stat"); err != nil {
		t.Skip("needs /proc")
	}
	rig := newEncoderRig(t, 200, 50*time.Millisecond)
	var requests sync.WaitGroup
	for i := range int32(12) {
		requests.Go(func() { _, _ = rig.session.GetVideoSegment(t.Context(), Original, i*16) })
	}
	time.Sleep(60 * time.Millisecond)
	rig.session.Destroy()
	requests.Wait()
	require.Eventually(t, func() bool { return len(rig.runningEncoders(t)) == 0 }, 3*time.Second, 20*time.Millisecond)
	require.NoDirExists(t, rig.session.Out)
}

func TestSegmentOutsideTheFileIsRefused(t *testing.T) {
	rig := newEncoderRig(t, 10, 0)
	for _, segment := range []int32{-1, 10, 1 << 30} {
		_, err := rig.session.getAudioPipeline(0).GetSegment(t.Context(), segment)
		require.Error(t, err)
	}
}

func TestInterruptedEncodeMatchesAnUninterruptedOne(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe is not installed")
	}

	source := filepath.Join(t.TempDir(), "source.mkv")
	output, err := exec.Command(ffmpeg, "-v", "error",
		"-f", "lavfi", "-i", "testsrc2=size=640x360:rate=24:duration=24",
		"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p", "-g", "48", "-keyint_min", "48", "-sc_threshold", "0",
		source).CombinedOutput()
	require.NoError(t, err, string(output))

	logger := zerolog.Nop()
	newSession := func() *Session {
		settings := &Settings{StreamDir: t.TempDir(), FfmpegPath: ffmpeg, FfprobePath: ffprobe, HwAccel: cpuProfile("medium")}
		info := &videofile.MediaInfo{Duration: 24, Video: &videofile.Video{Width: 640, Height: 360, Bitrate: 4_000_000}}
		session := NewSession(source, t.Name(), info, settings, NewGovernor(2, false, &logger), &logger)
		require.NoError(t, session.WaitReady())
		t.Cleanup(session.Destroy)
		return session
	}
	frames := func(session *Session, segment int32) string {
		path, err := session.GetVideoSegment(t.Context(), P360, segment)
		require.NoError(t, err)
		probe, err := exec.Command(ffprobe, "-v", "error", "-count_packets", "-select_streams", "v:0",
			"-show_entries", "stream=nb_read_packets", "-of", "csv=p=0", path).Output()
		require.NoError(t, err)
		return strings.Trim(strings.Split(strings.TrimSpace(string(probe)), "\n")[0], ",")
	}

	uninterrupted, interrupted := newSession(), newSession()
	tracker := newIdleTracker(interrupted, &logger)
	for segment := range int32(12) {
		if segment%3 == 1 {
			require.True(t, tracker.killQualityIfDead(source, P360))
		}
		require.Equal(t, frames(uninterrupted, segment), frames(interrupted, segment), "segment %d", segment)
	}
}
