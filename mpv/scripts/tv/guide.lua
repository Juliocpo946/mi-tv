-- Franja de programación.
local api = require("api")
local ui = require("ui")
local notices = require("notices")
local logo = require("logo")

local guide = {}

local BROWSE_SECONDS = 15
local DETAIL_SECONDS = 40
local MAX_LINES = 9
local INFO_SECONDS = 5

local overlay = ui.overlay(10)

local detail = false -- descripción completa
local mode -- nil: cerrada, "info": al cambiar de canal, "browse": navegando
local channels = {}
local programs = nil -- nil mientras se cargan
local index = 1 -- canal que se muestra en la franja
local position = 1 -- 1 es el primer programa que no ha terminado
local current -- canal que se está viendo
local request_id = 0 -- sirve para ignorar respuestas atrasadas
local hide_timer

function guide.is_browsing()
  return mode == "browse"
end

function guide.close()
  mode = nil
  detail = false
  request_id = request_id + 1
  if hide_timer then hide_timer:kill() end
  overlay:remove()
  logo.hide()
end

local function restart_timer(seconds)
  seconds = detail and DETAIL_SECONDS or seconds
  if hide_timer then hide_timer:kill() end
  hide_timer = mp.add_timeout(seconds, guide.close)
end

-- Convierte "2026-12-29T14:00:00-06:00" a segundos.
local function parse_time(value)
  local y, m, d, h, min, s, zone =
    value:match("^(%d+)-(%d+)-(%d+)T(%d+):(%d+):(%d+)[%.%d]*(.*)$")
  y, m, d = tonumber(y), tonumber(m), tonumber(d)

  if m <= 2 then y = y - 1 end
  local era = math.floor(y / 400)
  local year = y - era * 400
  local day = math.floor((153 * ((m + 9) % 12) + 2) / 5) + d - 1
  local days = era * 146097 + year * 365 + math.floor(year / 4)
    - math.floor(year / 100) + day - 719468

  local seconds = days * 86400 + h * 3600 + min * 60 + s

  local sign, zh, zm = zone:match("([+-])(%d+):(%d+)")
  if sign then
    local offset = zh * 3600 + zm * 60
    seconds = seconds - (sign == "+" and offset or -offset)
  end
  return seconds
end

local function clock(time)
  local text = os.date("%H:%M", time)
  if os.date("%Y%m%d", time) ~= os.date("%Y%m%d") then
    text = "Mañana " .. text
  end
  return text
end

-- Quita lo que ya terminó: nunca se muestra programación pasada.
local function pending()
  local now = os.time()
  local list = {}
  for _, p in ipairs(programs or {}) do
    if p.stop_at > now then list[#list + 1] = p end
  end
  return list
end

-- Parte un texto largo en renglones.
local function wrap(text, limit)
  local lines, line = {}, ""
  for word in text:gmatch("%S+") do
    if line == "" then
      line = word
    elseif #line + #word < limit then
      line = line .. " " .. word
    else
      lines[#lines + 1] = line
      line = word
    end
  end
  if line ~= "" then lines[#lines + 1] = line end
  return lines
end

local function draw_description(parts, width, text, top)
  if not detail then
    parts[#parts + 1] = ui.text(48, top, text, 22, ui.GRAY, 7, width - 96)
    return
  end

  if text == "" then text = "La guía no trae descripción." end
  local lines = wrap(text, math.floor((width - 96) / 11))
  if #lines > MAX_LINES then lines[MAX_LINES] = lines[MAX_LINES] .. "…" end
  for i = 1, math.min(#lines, MAX_LINES) do
    parts[#parts + 1] = ui.text(48, top + (i - 1) * 28, lines[i], 22, ui.WHITE)
  end
end

local function draw_program(parts, width, up)
  local list = pending()

  if not programs then
    parts[#parts + 1] = ui.text(48, 590 - up, "Cargando programación…", 28, ui.GRAY)
    return
  end
  if #list == 0 then
    parts[#parts + 1] = ui.text(48, 590 - up, "Sin programación disponible", 28, ui.GRAY)
    return
  end

  position = math.min(position, #list)
  local p = list[position]
  local now = os.time()
  local airing = p.start_at <= now

  local label = "DESPUÉS"
  local first_is_airing = list[1].start_at <= now
  if airing then
    label = "AHORA"
  elseif position == (first_is_airing and 2 or 1) then
    label = "SIGUE"
  end

  local hours = label .. "   " .. clock(p.start_at) .. " – " .. clock(p.stop_at)
  parts[#parts + 1] = ui.text(48, 564 - up, hours, 24, ui.GRAY)
  parts[#parts + 1] = ui.text(48, 595 - up, p.title, 32, ui.WHITE, 7, width - 96)

  if airing then
    local done = (now - p.start_at) / (p.stop_at - p.start_at)
    parts[#parts + 1] = ui.rect(48, 640 - up, 480, 6, ui.GRAY, "90")
    parts[#parts + 1] = ui.rect(48, 640 - up, math.max(1, math.floor(480 * done)), 6, ui.PROGRESS)
  end

  draw_description(parts, width, p.description or "", 655 - up)
end

local function draw()
  if not mode then return end
  local channel = channels[index]
  if not channel then return end

  local width = ui.width()
  local up = detail and 240 or 0 -- la franja crece con la descripción
  local parts = { ui.rect(0, 500 - up, width, 220 + up, ui.PANEL, "30") }

  local title = (channel.number or "—") .. " · " .. channel.name
  parts[#parts + 1] = ui.text(160, 516 - up, title, 34, ui.WHITE, 7, width - 472)

  local watching = current and channel.id == current.id
  local tag = "● VIENDO"
  if not watching then
    tag = current and ("Estás en el " .. current.number) or ""
  end
  parts[#parts + 1] = ui.text(width - 48, 522 - up, tag, 24, ui.GRAY, 9)

  draw_program(parts, width, up)

  if mode == "browse" then
    local ok = watching and "" or "OK: ir a este canal"
    local help = "▲▼ Canal   ◀▶ Horario   + Descripción   ? Cerrar   " .. ok
    parts[#parts + 1] = ui.text(width - 48, 688, help, 20, ui.WHITE, 9)
  end

  ui.draw(overlay, parts)
  logo.show(channel.logo, 48, 506 - up, 96, 54)
end

local function load_programs()
  local channel = channels[index]
  programs = nil
  position = 1
  request_id = request_id + 1
  local id = request_id
  draw()

  api.request("GET", "/guide/" .. channel.id, function(list, err)
    if id ~= request_id then return end
    if err then notices.alert(err, ui.RED) end

    programs = list or {}
    for _, p in ipairs(programs) do
      p.start_at = parse_time(p.start)
      p.stop_at = parse_time(p.stop)
    end
    draw()
  end)
end

local function find(id)
  for i, c in ipairs(channels) do
    if c.id == id then return i end
  end
end

-- Franja corta que aparece al cambiar de canal.
function guide.show_info(channel)
  current = channel
  channels = { channel }
  index = 1
  mode = "info"
  restart_timer(INFO_SECONDS)
  load_programs()
end

-- Abre la franja para recorrer canales y horarios.
function guide.open(with_detail)
  detail = with_detail or false
  mode = "browse"
  restart_timer(BROWSE_SECONDS)
  request_id = request_id + 1
  local id = request_id

  api.request("GET", "/channels", function(list, err)
    if id ~= request_id then return end
    if err or not list or #list == 0 then
      notices.alert(err or "No hay canales activos", ui.RED)
      guide.close()
      return
    end

    api.request("GET", "/current", function(channel)
      if id ~= request_id then return end
      channels = list
      current = channel
      index = channel and find(channel.id) or 1
      load_programs()
    end)
  end)
end

function guide.channel(delta)
  restart_timer(BROWSE_SECONDS)
  if #channels < 2 then return end
  index = (index - 1 + delta) % #channels + 1
  load_programs()
end

function guide.time(delta)
  restart_timer(BROWSE_SECONDS)
  position = math.max(1, math.min(position + delta, math.max(1, #pending())))
  draw()
end

function guide.toggle_detail()
  if not guide.is_browsing() then
    guide.open(true)
    return
  end
  detail = not detail
  restart_timer(BROWSE_SECONDS)
  draw()
end

function guide.has_detail()
  return detail
end

-- Devuelve el canal elegido, o nil si es el que ya se está viendo.
function guide.selected()
  local channel = channels[index]
  if channel and (not current or channel.id ~= current.id) then
    return channel
  end
end

return guide