<script setup>
defineProps({ current: Object })
defineEmits(['step', 'pause'])
</script>

<template>
  <p>{{ current ? 'Viendo: ' + (current.number || '—') + ' · ' + current.name : 'Elige un canal' }}</p>
  <button @click="$emit('step', 'prev')">◀ Anterior</button>
  <button @click="$emit('pause')">Pausa / Reanudar</button>
  <button @click="$emit('step', 'next')">Siguiente ▶</button>
</template>

<style scoped>
button { font-size: 1.1rem; padding: 12px; margin-right: 4px; }
</style>