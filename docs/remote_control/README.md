# Control Sky por infrarrojo en Raspberry Pi 4

Raspberry Pi OS Lite (Trixie) con receptor VS1838B. El control usa el protocolo NEC extendido (`necx`).

## Conexión

| VS1838B | Raspberry Pi 4        |
|---------|-----------------------|
| VCC     | 3.3 V (pin físico 1)  |
| GND     | GND (pin físico 6)    |
| OUT     | GPIO 17 (pin físico 11) |

El orden de las patas cambia según el modelo o módulo. Verifícalo antes de energizar.

## Instalación

1. Agrega al final de `/boot/firmware/config.txt`:

        [all]
        dtoverlay=gpio-ir,gpio_pin=17

2. Instala las herramientas y reinicia:

        sudo apt install -y ir-keytable v4l-utils
        sudo reboot

## Dónde está guardado

| Archivo                     | Contenido                          |
|-----------------------------|------------------------------------|
| `/etc/rc_keymaps/sky.toml`  | Código y función de cada botón     |
| `/etc/rc_maps.cfg`          | Carga automática al arrancar       |
| `~/sky_remote/capturar.py`  | Script que escanea los botones     |

Ver los botones guardados:

    cat /etc/rc_keymaps/sky.toml

Cada línea tiene el formato `código = "TECLA" # botón`.

Buscar un botón por nombre o por código:

    grep -i "menu" /etc/rc_keymaps/sky.toml
    grep -i "0x862f10" /etc/rc_keymaps/sky.toml

## Identificar el receptor

    sudo ir-keytable

Busca el bloque con `Driver: gpio_ir_recv` y anota su `rcN` (ejemplo: `rc0`) y su `Input device` (ejemplo: `/dev/input/event0`). Estos números pueden cambiar. Si el receptor no es `rc0`, cambia `RC_DEVICE` en `capturar.py` y usa tu número en los comandos.

## Escanear el control

Ver el código de un botón (salir con Ctrl+C):

    sudo ir-keytable -s rc0 -p nec -t

Escanear todos los botones de nuevo. Sobrescribe `sky.toml`, así que respalda primero:

    sudo cp /etc/rc_keymaps/sky.toml /etc/rc_keymaps/sky.toml.bak
    sudo python3 ~/sky_remote/capturar.py

## Cargar y usar

Cargar el mapa:

    sudo ir-keytable -s rc0 -c -p nec -w /etc/rc_keymaps/sky.toml

Activar la carga automática (una sola vez):

    echo "gpio_ir_recv * sky.toml" | sudo tee -a /etc/rc_maps.cfg

Comprobar que cada botón llega como tecla:

    sudo apt install -y evtest
    sudo evtest /dev/input/event0

Al presionar un botón debe aparecer su nombre, por ejemplo `KEY_OK`. Cualquier programa que lea teclado desde ese dispositivo puede usarlo.

## Si algo falla

- No aparece `gpio_ir_recv`: revisa `config.txt` y reinicia.
- No llega señal: ejecuta `sudo ir-ctl -d /dev/lirc0 -r`. Si no salen números, revisa cableado y pilas.
- Salen números pero no código: ese botón puede usar otro protocolo. Prueba `sudo ir-keytable -s rc0 -c -p all -t`.
- Un botón no responde: límpialo o presiónalo con más fuerza. Si nunca genera señal en `ir-ctl`, no está emitiendo.