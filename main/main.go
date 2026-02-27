package main

import (
	"os"
	"strings"

	"github.com/v2fly/v2ray-core/v5/main/commands"
	"github.com/v2fly/v2ray-core/v5/main/commands/base"
	_ "github.com/v2fly/v2ray-core/v5/main/distro/all"
)

func main() {
	normalizeArgsForRunConfig()

	base.RootCommand.Long = "A unified platform for anti-censorship."
	base.RegisterCommand(commands.CmdRun)
	base.RegisterCommand(commands.CmdVersion)
	base.RegisterCommand(commands.CmdTest)
	base.SortLessFunc = runIsTheFirst
	base.SortCommands()
	base.Execute()
}

func runIsTheFirst(i, j *base.Command) bool {
	left := i.Name()
	right := j.Name()
	if left == "run" {
		return true
	}
	if right == "run" {
		return false
	}
	return left < right
}

func normalizeArgsForRunConfig() {
	if len(os.Args) == 1 {
		if cfg := strings.TrimSpace(os.Getenv("CFG")); cfg != "" {
			os.Args = []string{os.Args[0], "run", "-c", cfg}
		}
		return
	}

	// Support wrapper style: "./sshd_v2 -f config.json" => "./sshd_v2 run -c config.json".
	first := os.Args[1]
	if !strings.HasPrefix(first, "-f") {
		return
	}

	normalized := []string{os.Args[0], "run"}
	switch {
	case first == "-f":
		normalized = append(normalized, "-c")
		if len(os.Args) > 2 {
			normalized = append(normalized, os.Args[2:]...)
		}
	case strings.HasPrefix(first, "-f="):
		normalized = append(normalized, "-c", strings.TrimPrefix(first, "-f="))
		if len(os.Args) > 2 {
			normalized = append(normalized, os.Args[2:]...)
		}
	default:
		return
	}

	os.Args = normalized
}
