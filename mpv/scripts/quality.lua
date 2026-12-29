local MAX = 480

mp.add_hook("on_preloaded", 50, function()
  local best, smallest
  for _, t in ipairs(mp.get_property_native("track-list", {})) do
    local h = t["demux-h"]
    if t.type == "video" and h then
      if h <= MAX and (not best or h > best["demux-h"]) then best = t end
      if not smallest or h < smallest["demux-h"] then smallest = t end
    end
  end

  local choice = best or smallest
  if choice then
    mp.set_property_number("vid", choice.id)
    mp.msg.info("Calidad elegida: " .. choice["demux-h"] .. "p")
  end
end)