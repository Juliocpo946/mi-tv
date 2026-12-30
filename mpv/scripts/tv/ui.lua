-- Herramientas para dibujar en pantalla.
local ui = {}

ui.HEIGHT = 720

ui.WHITE = "FFFFFF"
ui.GRAY = "C0C0C0"
ui.BLACK = "000000"
ui.PANEL = "14100C"
ui.PROGRESS = "668F2F"

-- Los colores de mpv van al revés: azul, verde, rojo.
ui.RED = "14147F"
ui.AMBER = "005A8C"
ui.BLUE = "823C14"
ui.GREEN = "326414"

function ui.width()
  local w, h = mp.get_osd_size()
  if not w or w == 0 or h == 0 then return 1280 end
  return math.floor(ui.HEIGHT * w / h)
end

local function escape(value)
  return (tostring(value)
    :gsub("\\", "/")
    :gsub("{", "(")
    :gsub("}", ")")
    :gsub("[\r\n]+", " "))
end

-- alpha: "00" es sólido y "FF" es invisible.
function ui.rect(x, y, w, h, color, alpha)
  return string.format(
    "{\\an7\\pos(0,0)\\bord0\\shad0\\1c&H%s&\\1a&H%s&\\p1}" ..
    "m %d %d l %d %d %d %d %d %d{\\p0}",
    color, alpha or "00", x, y, x + w, y, x + w, y + h, x, y + h)
end

-- align usa el teclado numérico: 7 izquierda, 8 centro, 9 derecha.
-- max_width recorta los textos largos.
function ui.text(x, y, value, size, color, align, max_width)
  local clip = ""
  if max_width then
    clip = string.format("\\clip(%d,%d,%d,%d)", x, y, x + max_width, y + size + 8)
  end
  return string.format(
    "{\\an%d\\pos(%d,%d)\\bord0\\shad0\\q2\\fs%d\\1c&H%s&%s}%s",
    align or 7, x, y, size, color or ui.WHITE, clip, escape(value))
end

function ui.overlay(z)
  local overlay = mp.create_osd_overlay("ass-events")
  overlay.z = z or 0
  return overlay
end

function ui.draw(overlay, parts)
  if #parts == 0 then
    overlay:remove()
    return
  end
  overlay.res_x = ui.width()
  overlay.res_y = ui.HEIGHT
  overlay.data = table.concat(parts, "\n")
  overlay:update()
end

return ui