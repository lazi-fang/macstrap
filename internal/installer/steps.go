package installer

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strings"
)

// ── Types ─────────────────────────────────────────────────────────────────────

type StepStatus int

const (
	StatusPending StepStatus = iota
	StatusRunning
	StatusDone
	StatusSkipped
	StatusFailed
)

type Step struct {
	Name   string
	Status StepStatus
	Err    error
}

type Installer struct {
	Steps       []*Step
	P10kData    []byte
	WeztermData []byte
	onUpdate    func(int)
}

// ── Constructor ───────────────────────────────────────────────────────────────

func New(onUpdate func(int)) *Installer {
	return &Installer{
		Steps: []*Step{
			{Name: "Xcode Command Line Tools"},
			{Name: "Homebrew"},
			{Name: "zsh (Homebrew)"},
			{Name: "git"},
			{Name: "Oh My Zsh"},
			{Name: "Powerlevel10k"},
			{Name: "zsh-autosuggestions"},
			{Name: "zsh-syntax-highlighting"},
			{Name: ".p10k.zsh"},
			{Name: "MesloLGS NF font"},
			{Name: "Visual Studio Code"},
			{Name: "WezTerm"},
			{Name: "WezTerm config"},
			{Name: "OrbStack"},
			{Name: "Default shell -> Homebrew zsh"},
		},
		onUpdate: onUpdate,
	}
}

func (ins *Installer) SetOnUpdate(fn func(int)) {
	ins.onUpdate = fn
}

func (ins *Installer) notify(i int) {
	if ins.onUpdate != nil {
		ins.onUpdate(i)
	}
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (ins *Installer) Run() error {
	for i, step := range ins.Steps {
		step.Status = StatusRunning
		ins.notify(i)

		var skipped bool
		var err error

		switch i {
		case 0:
			skipped, err = installXcodeCLT()
		case 1:
			skipped, err = installHomebrew()
		case 2:
			skipped, err = installBrewZsh()
		case 3:
			skipped, err = brewInstall("git")
		case 4:
			skipped, err = installOMZ()
		case 5:
			skipped, err = brewInstall("powerlevel10k")
			if err == nil && !skipped {
				err = appendZshrc("powerlevel10k.zsh-theme",
					"# ── Powerlevel10k ──────────────────────────────────\nsource $(brew --prefix)/share/powerlevel10k/powerlevel10k.zsh-theme")
			}
		case 6:
			skipped, err = brewInstall("zsh-autosuggestions")
			if err == nil && !skipped {
				err = appendZshrc("zsh-autosuggestions.zsh",
					"# ── zsh-autosuggestions ────────────────────────────\nsource $(brew --prefix)/share/zsh-autosuggestions/zsh-autosuggestions.zsh")
			}
		case 7:
			skipped, err = brewInstall("zsh-syntax-highlighting")
			if err == nil && !skipped {
				err = appendZshrc("zsh-syntax-highlighting.zsh",
					"# ── zsh-syntax-highlighting ────────────────────────\nsource $(brew --prefix)/share/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh")
			}
		case 8:
			skipped, err = restoreP10k(ins.P10kData)
			if err == nil && !skipped {
				err = appendZshrc("source ~/.p10k.zsh",
					"# ── P10k config ──────────────────────────────────────\n[[ ! -f ~/.p10k.zsh ]] || source ~/.p10k.zsh")
			}
		case 9:
			skipped, err = installCask("font-meslo-lg-nerd-font", "/Library/Fonts/MesloLGSNerdFont-Regular.ttf")
		case 10:
			skipped, err = installCask("visual-studio-code", "/Applications/Visual Studio Code.app")
		case 11:
			skipped, err = installCask("wezterm", "/Applications/WezTerm.app")
		case 12:
			skipped, err = restoreWezterm(ins.WeztermData)
		case 13:
			skipped, err = installCask("orbstack", "/Applications/OrbStack.app")
		case 14:
			skipped, err = setDefaultShell()
		}

		if err != nil {
			step.Status = StatusFailed
			step.Err = err
			ins.notify(i)
			return fmt.Errorf("步驟 %q 失敗：%w", step.Name, err)
		}

		if skipped {
			step.Status = StatusSkipped
		} else {
			step.Status = StatusDone
		}
		ins.notify(i)
	}
	return nil
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s\n%s", err.Error(), string(out))
	}
	return nil
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func brewPrefix() string {
	if runtime.GOARCH == "arm64" {
		return "/opt/homebrew"
	}
	return "/usr/local"
}

// ── 各步驟實作 ────────────────────────────────────────────────────────────────

func installXcodeCLT() (bool, error) {
	out, err := exec.Command("xcode-select", "-p").Output()
	if err == nil && len(strings.TrimSpace(string(out))) > 0 {
		return true, nil
	}
	touchFile := "/tmp/.com.apple.dt.CommandLineTools.installondemand.in-progress"
	os.WriteFile(touchFile, []byte{}, 0644)
	defer os.Remove(touchFile)

	listOut, _ := exec.Command("softwareupdate", "-l").CombinedOutput()
	pkg := ""
	for _, line := range strings.Split(string(listOut), "\n") {
		if strings.Contains(line, "Command Line Tools") {
			pkg = strings.TrimSpace(strings.TrimPrefix(line, "*"))
			pkg = strings.TrimSpace(strings.TrimPrefix(pkg, "Label:"))
		}
	}
	if pkg != "" {
		return false, run("sudo", "softwareupdate", "-i", pkg, "--agree-to-license")
	}
	return false, run("xcode-select", "--install")
}

func installHomebrew() (bool, error) {
	if commandExists("brew") {
		return true, nil
	}
	cmd := exec.Command("/bin/bash", "-c",
		`$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)`)
	cmd.Env = append(os.Environ(), "NONINTERACTIVE=1")
	if _, err := cmd.CombinedOutput(); err != nil {
		return false, err
	}
	prefix := brewPrefix()
	os.Setenv("PATH", prefix+"/bin:"+os.Getenv("PATH"))
	return false, nil
}

func installBrewZsh() (bool, error) {
	skipped, err := brewInstall("zsh")
	if err != nil {
		return false, err
	}
	brewZsh := brewPrefix() + "/bin/zsh"
	shells, _ := os.ReadFile("/etc/shells")
	if !strings.Contains(string(shells), brewZsh) {
		run("sudo", "sh", "-c", fmt.Sprintf("echo '%s' >> /etc/shells", brewZsh))
	}
	if err := initZshrc(); err != nil {
		return false, err
	}
	return skipped, nil
}

func installOMZ() (bool, error) {
	home, _ := os.UserHomeDir()
	if _, err := os.Stat(home + "/.oh-my-zsh"); err == nil {
		err = appendZshrc("source $ZSH/oh-my-zsh.sh",
			"# ── Oh My Zsh ──────────────────────────────────────\nexport ZSH=\"$HOME/.oh-my-zsh\"\nZSH_THEME=\"powerlevel10k/powerlevel10k\"\nplugins=(git)\nsource $ZSH/oh-my-zsh.sh")
		return true, err
	}
	cmd := exec.Command("/bin/sh", "-c",
		`$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)`)
	cmd.Env = append(os.Environ(), "RUNZSH=no", "CHSH=no")
	if _, err := cmd.CombinedOutput(); err != nil {
		return false, err
	}
	err := appendZshrc("source $ZSH/oh-my-zsh.sh",
		"# ── Oh My Zsh ──────────────────────────────────────\nexport ZSH=\"$HOME/.oh-my-zsh\"\nZSH_THEME=\"powerlevel10k/powerlevel10k\"\nplugins=(git)\nsource $ZSH/oh-my-zsh.sh")
	return false, err
}

func brewInstall(pkg string) (bool, error) {
	out, _ := exec.Command(brewPrefix()+"/bin/brew", "list", "--formula", pkg).Output()
	if strings.TrimSpace(string(out)) != "" {
		return true, nil
	}
	return false, run(brewPrefix()+"/bin/brew", "install", "--quiet", pkg)
}

func installCask(pkg, appPath string) (bool, error) {
	if _, err := os.Stat(appPath); err == nil {
		return true, nil
	}
	return false, run(brewPrefix()+"/bin/brew", "install", "--quiet", "--cask", pkg)
}

func setDefaultShell() (bool, error) {
	brewZsh := brewPrefix() + "/bin/zsh"
	if os.Getenv("SHELL") == brewZsh {
		return true, nil
	}
	u, err := user.Current()
	if err != nil {
		return false, err
	}
	return false, run("sudo", "chsh", "-s", brewZsh, u.Username)
}

func restoreP10k(data []byte) (bool, error) {
	if len(data) == 0 {
		return true, nil
	}
	home, _ := os.UserHomeDir()
	dest := home + "/.p10k.zsh"
	if _, err := os.Stat(dest); err == nil {
		return true, nil
	}
	return false, os.WriteFile(dest, data, 0644)
}

func restoreWezterm(data []byte) (bool, error) {
	if len(data) == 0 {
		return true, nil
	}
	home, _ := os.UserHomeDir()
	dir := home + "/.config/wezterm"
	dest := dir + "/wezterm.lua"
	if _, err := os.Stat(dest); err == nil {
		return true, nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, err
	}
	return false, os.WriteFile(dest, data, 0644)
}

// ── .zshrc 操作 ───────────────────────────────────────────────────────────────

func initZshrc() error {
	home, _ := os.UserHomeDir()
	zshrc := home + "/.zshrc"
	content, _ := os.ReadFile(zshrc)

	// 已初始化就跳過
	if strings.Contains(string(content), "MACSTRAP_INITIALIZED") {
		return nil
	}

	// 備份原始內容
	if len(content) > 0 {
		os.WriteFile(zshrc+".backup", content, 0644)
	}

	// p10k instant prompt 必須在最頂端，所以 prepend 到原有內容前面
	header := `# MACSTRAP_INITIALIZED

# ── Powerlevel10k instant prompt（必須最頂端）─────
if [[ -r "${XDG_CACHE_HOME:-$HOME/.cache}/p10k-instant-prompt-${(%):-%n}.zsh" ]]; then
  source "${XDG_CACHE_HOME:-$HOME/.cache}/p10k-instant-prompt-${(%):-%n}.zsh"
fi

`
	newContent := []byte(header)
	if len(content) > 0 {
		newContent = append(newContent, content...)
	}
	return os.WriteFile(zshrc, newContent, 0644)
}

func appendZshrc(marker, content string) error {
	home, _ := os.UserHomeDir()
	zshrc := home + "/.zshrc"
	data, _ := os.ReadFile(zshrc)
	if strings.Contains(string(data), marker) {
		return nil
	}
	f, err := os.OpenFile(zshrc, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "\n%s\n", content)
	return err
}
