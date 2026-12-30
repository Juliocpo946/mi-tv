-- Número marcado, alertas, volumen y silencio.
local ui = require("ui")

local notices = {}

local ALERT_SECONDS = 4
local VOLUME_SECONDS = 2

local corner = ui.overlay(30)
local volume_bar = ui.overlay(20)
local mute_icon = ui.overlay(20)

local number, alert, volume
local status = {} -- avisos que se quedan mientras dure la situación
local alert_timer, volume_timer

-- Acorta los textos largos para que no se salgan del cuadro.
local function shorten(text, limit)
  local count = 0
  for start in text:gmatch("()[%z\1-\127\194-\244][\128-\191]*") do
    count = count + 1
    if count > limit then
      return text:sub(1, start - 1) .. "…"
    end
  end
  return text
end

local function draw_corner()
  local parts = {}
  local right = ui.width() - 32
  local y = 32

  if number then
    parts[#parts + 1] = ui.rect(right - 180, y, 180, 90, ui.BLACK, "20")
    parts[#parts + 1] = ui.text(right - 90, y + 45, number, 68, ui.WHITE, 5)
    y = y + 102
  end

  local message = alert or status.loading or status.cache or status.pause
  if message then
    parts[#parts + 1] = ui.rect(right - 400, y, 400, 54, message.color, "40")
    parts[#parts + 1] = ui.text(right - 200, y + 27, shorten(message.text, 28), 26, ui.WHITE, 5)
  end

  ui.draw(corner, parts)
end

function notices.number(value)
  number = value
  draw_corner()
end

function notices.alert(text, color)
  alert = { text = text, color = color }
  draw_corner()

  if alert_timer then alert_timer:kill() end
  alert_timer = mp.add_timeout(ALERT_SECONDS, function()
    alert = nil
    draw_corner()
  end)
end

function notices.status(key, text, color)
  status[key] = text and { text = text, color = color } or nil
  draw_corner()
end

local function draw_volume()
  local parts = {}

  if volume then
    local x = math.floor(ui.width() / 2) - 200
    local filled = math.floor(200 * math.min(volume, 100) / 100)

    parts[#parts + 1] = ui.rect(x, 32, 400, 54, ui.BLACK, "50")
    parts[#parts + 1] = ui.text(x + 20, 59, "Volumen", 24, ui.WHITE, 4)
    parts[#parts + 1] = ui.rect(x + 120, 55, 200, 8, ui.GRAY, "90")
    if filled > 0 then
      parts[#parts + 1] = ui.rect(x + 120, 55, filled, 8, ui.WHITE)
    end
    parts[#parts + 1] = ui.text(x + 382, 59, math.floor(volume) .. "%", 24, ui.WHITE, 6)
  end

  ui.draw(volume_bar, parts)
end

function notices.volume(value)
  volume = value
  draw_volume()

  if volume_timer then volume_timer:kill() end
  volume_timer = mp.add_timeout(VOLUME_SECONDS, function()
    volume = nil
    draw_volume()
  end)
end

function notices.mute(muted)
  local parts = {}

  if muted then
    parts[#parts + 1] = ui.rect(32, 32, 76, 54, ui.BLACK, "50")
    -- Bocina
    parts[#parts + 1] = "{\\an7\\pos(0,0)\\bord0\\shad0\\1c&HFFFFFF&\\p1}" ..
      "m 46 51 l 54 51 66 41 66 77 54 67 46 67{\\p0}"
    parts[#parts + 1] = ui.text(87, 59, "✕", 30, ui.WHITE, 5)
  end

  ui.draw(mute_icon, parts)
end

return notices