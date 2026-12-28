<script setup>
const pausar = () => fetch('/api/pause', { method: 'POST' })
</script>

<template>
  <button @click="pausar">Pausa / Reanudar</button>
</template>