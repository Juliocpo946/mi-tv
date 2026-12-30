-- Control remoto y eventos de mpv.
local api = require("api")
local ui = require("ui")
local notices = require("notices")
local guide = require("guide")
local tuner = require("tuner")

local SLOW_SECONDS = 2

local function bind(keys, name, action, flags)
  for _, key in ipairs(keys) do
    mp.add_forced_key_binding(key, name .. "-" .. key, action, flags)
  end
end

-- Las flechas solo sirven para moverse dentro de la franja.
local function vertical(delta)
  if guide.is_browsing() then guide.channel(delta) end
end

local function horizontal(delta)
  if guide.is_browsing() then guide.time(delta) end
end

-- Botones de canal + y − del control.
local function zap(delta)
  guide.close()
  if delta > 0 then tuner.next() else tuner.previous() end
end

local function ok()
  if tuner.is_typing() then
    guide.close()
    tuner.confirm()
  elseif guide.is_browsing() then
    local channel = guide.selected()
    guide.close()
    if channel then tuner.play(channel) end
  end
end

local function toggle_guide()
  if guide.is_browsing() then
    guide.close()
  else
    guide.open()
  end
end

local function back()
  if tuner.is_typing() then
    tuner.cancel()
  elseif guide.has_detail() then
    guide.toggle_detail()
  else
    guide.close()
  end
end

bind({ "UP" }, "up", function() vertical(1) end)
bind({ "DOWN" }, "down", function() vertical(-1) end)
bind({ "LEFT" }, "left", function() horizontal(-1) end, { repeatable = true })
bind({ "RIGHT" }, "right", function() horizontal(1) end, { repeatable = true })
bind({ "PGUP" }, "channel-up", function() zap(1) end)
bind({ "PGDWN" }, "channel-down", function() zap(-1) end)
bind({ "ENTER", "KP_ENTER" }, "ok", ok)
bind({ "ESC", "BS" }, "back", back)
bind({ "?" }, "guide", toggle_guide)
bind({ "+", "KP_ADD" }, "detail", guide.toggle_detail)
bind({ "f" }, "favorite", tuner.toggle_favorite)

for d = 0, 9 do
  bind({ tostring(d), "KP" .. d }, "digit" .. d, function()
    guide.close()
    tuner.digit(d)
  end)
end

local function loading(text)
  notices.status("loading", text ~= "" and text or nil, ui.BLUE)
end

-- El servidor avisa en cuanto empieza a cambiar de canal.
mp.register_script_message("loading", loading)

mp.register_event("file-loaded", function()
  loading("")
  api.request("GET", "/current", function(channel)
    -- No interrumpe si estás revisando la programación.
    if channel and not guide.is_browsing() then
      guide.show_info(channel)
    end
  end)
end)

mp.register_event("end-file", function(event)
  if event.reason == "error" then
    loading("")
    notices.alert("Canal no disponible", ui.RED)
  end
end)

local first_volume = true
mp.observe_property("volume", "number", function(_, value)
  if first_volume then
    first_volume = false
    return
  end
  if value then notices.volume(value) end
end)

mp.observe_property("mute", "bool", function(_, muted)
  notices.mute(muted)
end)

mp.observe_property("pause", "bool", function(_, paused)
  notices.status("pause", paused and "En pausa" or nil, ui.BLUE)
end)

local slow_timer
mp.observe_property("paused-for-cache", "bool", function(_, waiting)
  if slow_timer then slow_timer:kill() end
  if waiting then
    slow_timer = mp.add_timeout(SLOW_SECONDS, function()
      notices.status("cache", "Conexión lenta", ui.AMBER)
    end)
  else
    notices.status("cache", nil)
  end
end)