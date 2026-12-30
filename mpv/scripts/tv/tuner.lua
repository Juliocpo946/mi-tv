-- Cambio de canal, número marcado y favoritos.
local api = require("api")
local ui = require("ui")
local notices = require("notices")

local tuner = {}

local DIGIT_SECONDS = 2
local MAX_DIGITS = 4

local typed = ""
local digit_timer
local busy = false -- evita pedir otro cambio antes de terminar el anterior

local function change(path)
  if busy then return end
  busy = true
  api.request("POST", path, function(_, err)
    busy = false
    if err then notices.alert(err, ui.RED) end
  end)
end

function tuner.play(channel)
  change("/play/" .. channel.id)
end

function tuner.next()
  change("/next")
end

function tuner.previous()
  change("/prev")
end

function tuner.is_typing()
  return typed ~= ""
end

function tuner.cancel()
  typed = ""
  if digit_timer then digit_timer:kill() end
  notices.number(nil)
end

function tuner.confirm()
  local wanted = tonumber(typed)
  tuner.cancel()
  if not wanted then return end

  api.request("GET", "/channels", function(list, err)
    if err then
      notices.alert(err, ui.RED)
      return
    end
    for _, c in ipairs(list or {}) do
      if c.number == wanted then
        tuner.play(c)
        return
      end
    end
    notices.alert("No existe el canal " .. wanted, ui.RED)
  end)
end

function tuner.digit(d)
  if #typed >= MAX_DIGITS then typed = "" end
  typed = typed .. d
  notices.number(typed)

  if digit_timer then digit_timer:kill() end
  digit_timer = mp.add_timeout(DIGIT_SECONDS, tuner.confirm)
end

function tuner.toggle_favorite()
  api.request("GET", "/current", function(channel, err)
    if err or not channel then
      notices.alert(err or "No hay canal activo", ui.RED)
      return
    end

    api.request("GET", "/favorites", function(ids, list_err)
      if list_err then
        notices.alert(list_err, ui.RED)
        return
      end

      local saved = false
      for _, id in ipairs(ids or {}) do
        if id == channel.id then saved = true end
      end

      api.request(saved and "DELETE" or "PUT", "/favorites/" .. channel.id, function(_, set_err)
        if set_err then
          notices.alert(set_err, ui.RED)
        elseif saved then
          notices.alert("Quitado de favoritos", ui.BLUE)
        else
          notices.alert("Guardado en favoritos", ui.GREEN)
        end
      end)
    end)
  end)
end

return tuner