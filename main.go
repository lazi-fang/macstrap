package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	_ "embed"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lazi-fang/macstrap/internal/installer"
	"github.com/lazi-fang/macstrap/internal/tui"
)

//go:embed embed/.p10k.zsh
var p10kData []byte

//go:embed embed/wezterm.lua
var weztermData []byte

func main() {
	// bubbletea 啟動前先取得 sudo 快取（需要 stdin）
	if err := sudoKeepAlive(); err != nil {
		fmt.Fprintln(os.Stderr, "sudo 驗證失敗:", err)
		os.Exit(1)
	}

	ins := installer.New(nil)
	ins.P10kData = p10kData
	ins.WeztermData = weztermData

	m := tui.New(ins)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// sudoKeepAlive 問一次密碼，背景每 55 秒 refresh，全程只輸入一次
func sudoKeepAlive() error {
	cmd := exec.Command("sudo", "-v")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	go func() {
		for {
			time.Sleep(55 * time.Second)
			exec.Command("sudo", "-n", "true").Run()
		}
	}()
	return nil
}
