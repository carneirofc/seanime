package plugin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"seanime/internal/security"
	"seanime/internal/util"
	"slices"
	"strings"
)

var errCmdChanged = errors.New("command path and arguments cannot be changed after they were authorized")

// Cmd is the command handed to extension scripts by $os.cmd.
//
// It has the shape of exec.Cmd but keeps the real one out of reach. Scripts can assign to
// every exported field, so an exec.Cmd would let one get "ls" authorized and then point
// path and args at something else.
type Cmd struct {
	Path         string
	Args         []string
	Env          []string
	Dir          string
	Stdin        io.Reader
	Stdout       io.Writer
	Stderr       io.Writer
	ExtraFiles   []*os.File
	Process      *os.Process
	ProcessState *os.ProcessState
	Err          error
	Cancel       func() error

	cmd *exec.Cmd
}

// newCmd builds a command whose name and arguments have already been authorized.
func newCmd(name string, arg ...string) (*Cmd, error) {
	// The command name comes from the extension manifest, so it must not be
	// something the extension could have written to disk itself.
	resolved, err := security.ValidateExecutablePath(name)
	if err != nil {
		return nil, fmt.Errorf("command (%s) refused: %w", name, err)
	}

	cmd := util.NewCmdCtx(context.Background(), resolved, arg...)
	c := &Cmd{
		Path:   cmd.Path,
		Args:   slices.Clone(cmd.Args),
		Env:    slices.Clone(cmd.Env),
		Dir:    cmd.Dir,
		Err:    cmd.Err,
		Cancel: cmd.Cancel,
		cmd:    cmd,
	}
	return c, nil
}

// apply copies the settings a script may choose onto the real command.
func (c *Cmd) apply() error {
	if c.Path != c.cmd.Path || !slices.Equal(c.Args, c.cmd.Args) {
		return errCmdChanged
	}
	for _, entry := range c.Env {
		// These make the dynamic loader run a library of the script's choosing inside the
		// authorized program.
		key, _, _ := strings.Cut(entry, "=")
		if key = strings.ToUpper(key); strings.HasPrefix(key, "LD_") || strings.HasPrefix(key, "DYLD_") {
			return fmt.Errorf("environment variable %s is not allowed", key)
		}
	}

	c.cmd.Env = slices.Clone(c.Env)
	c.cmd.Dir = c.Dir
	c.cmd.Stdin = c.Stdin
	c.cmd.Stdout = c.Stdout
	c.cmd.Stderr = c.Stderr
	c.cmd.ExtraFiles = slices.Clone(c.ExtraFiles)
	return nil
}

// sync publishes the state of the real command to the script.
func (c *Cmd) sync() {
	c.Stdin = c.cmd.Stdin
	c.Stdout = c.cmd.Stdout
	c.Stderr = c.cmd.Stderr
	c.Process = c.cmd.Process
	c.ProcessState = c.cmd.ProcessState
	c.Err = c.cmd.Err
}

func (c *Cmd) Start() error {
	if err := c.apply(); err != nil {
		return err
	}
	defer c.sync()
	return c.cmd.Start()
}

func (c *Cmd) Wait() error {
	defer c.sync()
	return c.cmd.Wait()
}

func (c *Cmd) Run() error {
	if err := c.apply(); err != nil {
		return err
	}
	defer c.sync()
	return c.cmd.Run()
}

func (c *Cmd) Output() ([]byte, error) {
	if err := c.apply(); err != nil {
		return nil, err
	}
	defer c.sync()
	return c.cmd.Output()
}

func (c *Cmd) CombinedOutput() ([]byte, error) {
	if err := c.apply(); err != nil {
		return nil, err
	}
	defer c.sync()
	return c.cmd.CombinedOutput()
}

func (c *Cmd) StdinPipe() (io.WriteCloser, error) {
	if err := c.apply(); err != nil {
		return nil, err
	}
	defer c.sync()
	return c.cmd.StdinPipe()
}

func (c *Cmd) StdoutPipe() (io.ReadCloser, error) {
	if err := c.apply(); err != nil {
		return nil, err
	}
	defer c.sync()
	return c.cmd.StdoutPipe()
}

func (c *Cmd) StderrPipe() (io.ReadCloser, error) {
	if err := c.apply(); err != nil {
		return nil, err
	}
	defer c.sync()
	return c.cmd.StderrPipe()
}

func (c *Cmd) Environ() []string {
	if c.apply() != nil {
		return nil
	}
	return c.cmd.Environ()
}

func (c *Cmd) String() string {
	return c.cmd.String()
}
