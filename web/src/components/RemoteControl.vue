<script setup>
defineEmits(['press', 'step', 'pause'])

const digits = ['1', '2', '3', '4', '5', '6', '7', '8', '9']
</script>

<template>
  <section class="remote" aria-label="Control remoto">
    <div class="grid">
      <button @click="$emit('press', 'MUTE')">Silencio</button>
      <button @click="$emit('pause')">Pausa</button>
      <button @click="$emit('press', 'ESC')">Atrás</button>
    </div>

    <div class="grid">
      <button aria-label="Abrir o cerrar la franja" @click="$emit('press', 'GUIDE')">?</button>
      <button aria-label="Arriba" @click="$emit('press', 'UP')">▲</button>
      <button aria-label="Ver descripción" @click="$emit('press', 'DESCRIPTION')">+</button>
      <button aria-label="Izquierda" @click="$emit('press', 'LEFT')">◀</button>
      <button class="ok" @click="$emit('press', 'ENTER')">OK</button>
      <button aria-label="Derecha" @click="$emit('press', 'RIGHT')">▶</button>
      <span></span>
      <button aria-label="Abajo" @click="$emit('press', 'DOWN')">▼</button>
      <span></span>
    </div>

    <div class="grid">
      <button @click="$emit('press', 'VOLUME_UP')">Vol +</button>
      <span></span>
      <button @click="$emit('step', 'next')">Canal +</button>
      <button @click="$emit('press', 'VOLUME_DOWN')">Vol −</button>
      <span></span>
      <button @click="$emit('step', 'prev')">Canal −</button>
    </div>

    <details>
      <summary>Teclado numérico</summary>
      <div class="grid">
        <button v-for="d in digits" :key="d" @click="$emit('press', d)">{{ d }}</button>
        <span></span>
        <button @click="$emit('press', '0')">0</button>
      </div>
    </details>
  </section>
</template>

<style scoped>
.remote { background: var(--panel); border: 1px solid var(--line); border-radius: 12px; padding: 16px; }
.grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; margin-bottom: 16px; }
button { min-height: 56px; touch-action: manipulation; }
.ok { font-weight: bold; }
summary { cursor: pointer; padding: 8px 0; }
details .grid { margin: 8px 0 0; }
</style>