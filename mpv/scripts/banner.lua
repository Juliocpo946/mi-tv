local banner = mp.create_osd_overlay("ass-events")
local timer = mp.add_timeout(4, function() banner:remove() end)
timer:kill()

mp.register_event("file-loaded", function()
  local name = mp.get_property("media-title", "")
  banner.data = "{\\an1\\fs40\\bord3\\1c&HFFFFFF&}" .. name
  banner:update()
  timer:kill()
  timer:resume()
end)