import glob
import os
import select
import struct
import subprocess
import sys
from datetime import datetime

RC_DEVICE = "rc0"
PROTOCOL = "nec"
VARIANT = "necx"
KEYMAP_PATH = "/etc/rc_keymaps/sky.toml"
TIMEOUT_S = 10
RELEASE_S = 0.5
EVENT_FORMAT = "llHHi"
EVENT_SIZE = struct.calcsize(EVENT_FORMAT)
EV_MSC, MSC_SCAN = 4, 4

BUTTONS = [
    ("TV/VIDEO", "KEY_VIDEO"), ("ENCENDIDO (rojo)", "KEY_POWER"),
    ("MENU", "KEY_MENU"), ("GUIDE", "KEY_EPG"),
    ("TV EXIT", "KEY_EXIT"), ("MOSAICO", "KEY_LIST"),
    ("ARRIBA", "KEY_UP"), ("ABAJO", "KEY_DOWN"),
    ("IZQUIERDA", "KEY_LEFT"), ("DERECHA", "KEY_RIGHT"), ("OK", "KEY_OK"),
    ("+ (informacion)", "KEY_INFO"), ("REGRESAR (flecha circular)", "KEY_BACK"),
    ("? (ayuda)", "KEY_HELP"),
    ("VOL arriba", "KEY_VOLUMEUP"), ("VOL abajo", "KEY_VOLUMEDOWN"),
    ("ESTRELLA (favoritos)", "KEY_FAVORITES"), ("MUTE", "KEY_MUTE"),
    ("CH +", "KEY_CHANNELUP"), ("CH -", "KEY_CHANNELDOWN"),
    ("ROJO", "KEY_RED"), ("VERDE", "KEY_GREEN"),
    ("AMARILLO", "KEY_YELLOW"), ("AZUL", "KEY_BLUE"),
    *[(str(n), f"KEY_{n}") for n in range(1, 10)],
    ("SUBTITULOS (CC)", "KEY_SUBTITLE"), ("0", "KEY_0"),
    ("NOTA MUSICAL (audio)", "KEY_AUDIO"),
]


def log_error(message):
    stamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
    print(f"[{stamp}] [CAPTURA] [ERROR] {message}", file=sys.stderr)


def event_path(rc_device):
    matches = glob.glob(f"/sys/class/rc/{rc_device}/input*/event*")
    return f"/dev/input/{os.path.basename(matches[0])}" if matches else None


def drain(fd):
    while select.select([fd], [], [], 0)[0]:
        os.read(fd, EVENT_SIZE)


def read_scancode(fd, timeout):
    while select.select([fd], [], [], timeout)[0]:
        *_, kind, code, value = struct.unpack(EVENT_FORMAT, os.read(fd, EVENT_SIZE))
        if (kind, code) == (EV_MSC, MSC_SCAN):
            return value
    return None


def build_keymap(buttons):
    header = (
        f'[[protocols]]\nname = "sky"\nprotocol = "{PROTOCOL}"\n'
        f'variant = "{VARIANT}"\n[protocols.scancodes]\n'
    )
    lines = [f'0x{code:x} = "{key}" # {name}' for code, (key, name) in buttons.items()]
    return header + "\n".join(lines) + "\n"


def save(path, content):
    with open(path, "w", encoding="utf-8") as file:
        file.write(content)


def wait_release(fd):
    while read_scancode(fd, RELEASE_S) is not None:
        pass


def read_press(fd, prompt):
    drain(fd)
    print(prompt)
    code = read_scancode(fd, TIMEOUT_S)
    if code is not None:
        wait_release(fd)
    return code


def capture_button(fd, label, used):
    while True:
        code = read_press(fd, f"Presiona: {label}")
        if code is None:
            if input("Sin senal. Enter = reintentar, s = saltar: ").strip().lower() == "s":
                return None
        elif code in used:
            print(f"Ese codigo ya es {used[code][1]}. Intenta de nuevo")
        elif read_press(fd, f"Confirma: presiona {label} otra vez") == code:
            return code
        else:
            print("No coincide. Intenta de nuevo")


def capture(fd):
    buttons, skipped = {}, []
    for index, (label, key) in enumerate(BUTTONS, 1):
        print(f"\n[{index}/{len(BUTTONS)}]")
        code = capture_button(fd, label, buttons)
        if code is None:
            skipped.append(label)
            continue
        buttons[code] = (key, label)
        save(KEYMAP_PATH, build_keymap(buttons))
        print(f"OK 0x{code:x} -> {key}")
    print(f"\nGuardados: {len(buttons)}. Saltados: {', '.join(skipped) or 'ninguno'}")


def main():
    try:
        subprocess.run(["ir-keytable", "-s", RC_DEVICE, "-p", PROTOCOL], check=True)
        path = event_path(RC_DEVICE)
        if path is None:
            log_error(f"Receptor no encontrado ({RC_DEVICE})")
            sys.exit(1)
        fd = os.open(path, os.O_RDONLY)
        try:
            capture(fd)
        finally:
            os.close(fd)
    except (OSError, subprocess.CalledProcessError) as error:
        log_error(str(error))
        sys.exit(1)
    except KeyboardInterrupt:
        print()


if __name__ == "__main__":
    main()