# macstrap

一鍵 bootstrap 全新 Mac 開發環境的 TUI 工具。

執行後會依序檢查並安裝：

1. Xcode Command Line Tools
2. Homebrew
3. Homebrew 版 zsh（並加入 `/etc/shells`）
4. git
5. Oh My Zsh
6. Powerlevel10k
7. zsh-autosuggestions
8. zsh-syntax-highlighting
9. 內嵌的 `.p10k.zsh` 設定
10. MesloLGS Nerd Font 字型
11. Visual Studio Code
12. WezTerm
13. 內嵌的 `wezterm.lua` 設定
14. OrbStack
15. 把預設 shell 切成 Homebrew 版 zsh

每個步驟都會先檢查是否已安裝，已存在就自動跳過；失敗會直接中止並顯示錯誤。

binary 是 **Universal Binary**，同一份檔案在 Apple Silicon 與 Intel Mac 都能跑。

---

## 在新機上安裝與執行

新機通常只有內建 `curl`，沒有 git、沒有 Go。直接從 GitHub raw 拉下已編譯好的 binary 即可：

```bash
curl -fsSL https://raw.githubusercontent.com/lazi-fang/macstrap/main/macstrap -o macstrap \
  && chmod +x macstrap \
  && ./macstrap
```

一行版：

```bash
curl -fsSL https://raw.githubusercontent.com/lazi-fang/macstrap/main/macstrap -o macstrap && chmod +x macstrap && ./macstrap
```

執行後會先問一次 `sudo` 密碼（安裝 Command Line Tools、改預設 shell 會用到），之後全程免再輸入。

> **注意**：因為 binary 不是從 App Store / 簽名 developer 下載，macOS Gatekeeper 第一次可能會擋。如遇到 *「無法打開，因為無法驗證開發者」*，執行：
>
> ```bash
> xattr -dr com.apple.quarantine ./macstrap
> ```
>
> 再重新 `./macstrap` 即可。

---

## 從原始碼編譯（有 Go 環境時）

```bash
make build
```

會用 `lipo` 把 `arm64` 與 `amd64` 兩個 binary 合成一份 Universal Binary `macstrap`。

清除產物：

```bash
make clean
```

---

## 專案結構

```
.
├── main.go                    # 進入點，embed .p10k.zsh / wezterm.lua
├── Makefile                   # 產 Universal Binary
├── embed/
│   ├── .p10k.zsh              # Powerlevel10k 設定（內嵌進 binary）
│   └── wezterm.lua            # WezTerm 設定（內嵌進 binary）
└── internal/
    ├── installer/steps.go     # 所有安裝步驟
    └── tui/ui.go              # bubbletea TUI
```

設定檔（`.p10k.zsh` / `wezterm.lua`）透過 Go 的 `//go:embed` 直接打包進 binary，新機上不需要額外檔案。
