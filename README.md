# mi-tv

## Arranque

Cada comando se ejecuta en su propia terminal, desde la carpeta `mi-tv`.

### 1. Servidor

```
go run .
```

### 2. Interfaz web

```
cd web
npm install
npm run dev -- --host
```

`npm install` solo es necesario la primera vez.

### 3. Reproductor

Windows (PowerShell):

```
mpv --config-dir=mpv --idle=yes --force-window=yes --input-ipc-server=\\.\pipe\mpv
```

Raspberry Pi (Linux):

```
mpv --config-dir=mpv --idle=yes --force-window=yes --input-ipc-server=/tmp/mpv.sock
```