-- Habla con el servidor de Go usando curl.
local utils = require("mp.utils")

local api = {}

local BASE = "http://localhost:8080/api"

-- done(datos, error): si error es nil, todo salió bien.
function api.request(method, path, done)
  mp.command_native_async({
    name = "subprocess",
    playback_only = false,
    capture_stdout = true,
    args = { "curl", "-s", "-m", "20", "-X", method, "-w", "\n%{http_code}", BASE .. path },
  }, function(success, result)
    if not success or result.status ~= 0 then
      done(nil, "Sin conexión con el servidor")
      return
    end

    local body, code = result.stdout:match("^(.*)\n(%d+)$")
    if code ~= "200" then
      local message = (body or ""):gsub("%s+$", "")
      done(nil, message ~= "" and message or "Error del servidor")
      return
    end

    done(utils.parse_json(body), nil)
  end)
end

return api