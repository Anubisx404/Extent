package codemods

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Anubisx404/Extent/internal/process"
)

type Command struct {
	Runtime string   `json:"runtime"`
	Command []string `json:"command"`
}
type RunResult struct {
	Commands     []Command `json:"commands"`
	Output       []string  `json:"output,omitempty"`
	Experimental bool      `json:"experimental"`
	Warning      string    `json:"warning,omitempty"`
}

type CommandRunner interface {
	Run(context.Context, string, ...string) process.Result
}

func PlanCommands(root string) []Command {
	var commands []Command
	if exists(filepath.Join(root, "package.json")) {
		commands = append(commands, Command{"node", []string{"node", filepath.Join("extent.codemods", "node", "deep-instrument.mjs"), root}})
	}
	if exists(filepath.Join(root, "requirements.txt")) || exists(filepath.Join(root, "pyproject.toml")) {
		commands = append(commands, Command{"python", []string{"python", filepath.Join("extent.codemods", "python", "deep_instrument.py"), root}})
	}
	if hasDotnetFiles(root) {
		commands = append(commands, Command{"dotnet", []string{"dotnet", "run", "--project", filepath.Join("extent.codemods", "dotnet", "Extent.Codemods.csproj"), "--", root}})
	}
	if exists(filepath.Join(root, "pom.xml")) || exists(filepath.Join(root, "build.gradle")) || exists(filepath.Join(root, "build.gradle.kts")) {
		commands = append(commands, Command{"java", []string{"java", "-cp", filepath.Join("extent.codemods", "java", "*"), "ExtentJavaParserPatcher", root}})
	}
	return commands
}

func Prepare(ctx context.Context, root string, runner CommandRunner) error {
	nodeDir := filepath.Join(root, "extent.codemods", "node")
	if exists(filepath.Join(nodeDir, "package.json")) && !exists(filepath.Join(nodeDir, "node_modules", "ts-morph")) {
		res := runner.Run(ctx, "npm", "install", "--prefix", nodeDir)
		if res.Err != nil {
			return fmt.Errorf("failed to install ts-morph for node codemods: %w", res.Err)
		}
	}
	return nil
}

func Run(root string) (RunResult, error) {
	return RunContext(context.Background(), root, process.Runner{Dir: root})
}
func RunContext(ctx context.Context, root string, runner CommandRunner) (RunResult, error) {
	commands := PlanCommands(root)
	result := RunResult{Commands: commands}
	if len(commands) > 0 {
		result.Experimental = true
		result.Warning = "deep codemods mutate target source outside the Extent file transaction; use only after review with a clean worktree"
	}
	for _, command := range commands {
		if len(command.Command) == 0 {
			continue
		}
		r := runner.Run(ctx, command.Command[0], command.Command[1:]...)
		if r.Stdout != "" || r.Stderr != "" {
			result.Output = append(result.Output, strings.TrimSpace(r.Stdout+r.Stderr))
		}
		if r.Err != nil {
			if command.Runtime == "node" && !exists(filepath.Join(root, "extent.codemods", "node", "node_modules", "ts-morph")) {
				result.Warning = "node codemod requires installing ts-morph in extent.codemods/node; " + result.Warning
			}
			if command.Runtime == "java" {
				jars, _ := filepath.Glob(filepath.Join(root, "extent.codemods", "java", "*.jar"))
				if len(jars) == 0 {
					result.Warning = "java codemod requires compiled ExtentJavaParserPatcher and javaparser-core jar in extent.codemods/java; " + result.Warning
				}
			}
			return result, &Failure{Runtime: command.Runtime, Command: command.Command, Result: r}
		}
	}
	return result, nil
}

type Failure struct {
	Runtime string
	Command []string
	Result  process.Result
}

func (e *Failure) Error() string {
	if e.Result.TimedOut {
		return e.Runtime + " codemod timed out: " + strings.Join(e.Command, " ")
	}
	return fmt.Sprintf("%s codemod failed (exit %d): %s", e.Runtime, e.Result.ExitCode, strings.Join(e.Command, " "))
}
func exists(path string) bool { _, err := os.Stat(path); return err == nil }
func hasDotnetFiles(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		lower := strings.ToLower(d.Name())
		if strings.HasSuffix(lower, ".csproj") || strings.HasSuffix(lower, ".sln") || strings.HasSuffix(lower, ".slnx") || strings.HasSuffix(lower, ".slnf") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
