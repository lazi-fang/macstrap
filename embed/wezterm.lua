local wezterm = require 'wezterm'
local conf = wezterm.config_builder()

-- 只有一個標籤頁時, 隱藏標籤欄
conf.hide_tab_bar_if_only_one_tab = true

-- 更改字體
conf.font = wezterm.font('MesloLGS NF', { weight = 'Regular'})
conf.font_size = 14


-- 隱藏標題欄
conf.window_decorations = 'TITLE | RESIZE'

-- 背景透明度
conf.window_background_opacity = 0.95

-- 背景模糊效果
conf.macos_window_background_blur = 20


conf.color_scheme = 'Tokyo Night'


conf.foreground_text_hsb = {
  brightness = 0.75,
}

--
conf.default_cursor_style = 'SteadyBar'


conf.window_padding = {
  left = 2,
  right = 2,
  top = 0,
  bottom = 0,
}






return conf
