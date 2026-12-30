-- Muestra el logo del canal. El mismo mpv convierte la imagen.
local utils = require("mp.utils")
local ui = require("ui")

local logo = {}

local ID = 1
local TEMP = os.getenv("TEMP") or "/tmp"

local wanted -- archivo que debe verse ahora
local requested = {} -- logos que ya se pidieron

local function file_name(url, w, h)
  local hash = 0
  for i = 1, #url do
    hash = (hash * 31 + url:byte(i)) % 2147483647
  end
  return utils.join_path(TEMP, string.format("mitv-%d-%dx%d.bgra", hash, w, h))
end

local function ready(path, w, h)
  local info = utils.file_info(path)
  return info ~= nil and info.size == w * h * 4
end

local function convert(url, path, w, h, done)
  local filter = string.format(
    "lavfi=[scale=%d:%d:force_original_aspect_ratio=decrease,format=rgba," ..
    "pad=%d:%d:-1:-1:color=black@0,format=gbrap,premultiply=inplace=1,format=bgra]",
    w, h, w, h)
  mp.command_native_async({
    name = "subprocess",
    playback_only = false,
    capture_stdout = true,
    capture_stderr = true,
    args = {
      "mpv", "--no-config", "--really-quiet", "--no-audio", "--frames=1",
      "--network-timeout=10", "--vf=" .. filter,
      "--of=rawvideo", "--ovc=rawvideo", "--o=" .. path, url,
    },
  }, done)
end

function logo.hide()
  wanted = nil
  mp.commandv("overlay-remove", ID)
end

-- Las medidas están en la misma escala de 720 que la franja.
function logo.show(url, x, y, w, h)
  local _, height = mp.get_osd_size()
  if not url or url == "" or not height or height == 0 then
    logo.hide()
    return
  end

  local scale = height / ui.HEIGHT
  x, y = math.floor(x * scale), math.floor(y * scale)
  w, h = math.floor(w * scale), math.floor(h * scale)
  local path = file_name(url, w, h)
  wanted = path

  local function add()
    mp.commandv("overlay-add", ID, x, y, path, 0, "bgra", w, h, w * 4)
  end

  if ready(path, w, h) then
    add()
    return
  end

  mp.commandv("overlay-remove", ID)
  if requested[path] then return end
  requested[path] = true

  convert(url, path, w, h, function()
    if wanted == path and ready(path, w, h) then add() end
  end)
end

return logo