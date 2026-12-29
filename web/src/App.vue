<script setup>
import PlayerControls from './components/PlayerControls.vue'
import ChannelList from './components/ChannelList.vue'
import { useTV } from './composables/useTV'

const {
  current, search, error, category, categories,
  visible, isFav, play, step, pause, toggle,
} = useTV()
</script>

<template>
  <main>
    <header>
      <PlayerControls :current="current" @step="step" @pause="pause" />
      <input v-model="search" placeholder="Buscar canal" />
      <select v-model="category" aria-label="Categoría">
        <option value="">Todas las categorías</option>
        <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
      </select>
      <p v-if="error" role="alert">{{ error }}</p>
    </header>

    <ChannelList :channels="visible" :is-fav="isFav" @play="play" @toggle="toggle" />
  </main>
</template>

<style scoped>
main { max-width: 480px; margin: auto; padding: 12px; }
header { position: sticky; top: 0; background: Canvas; padding: 8px 0; }
input, select { width: 100%; box-sizing: border-box; font-size: 1.1rem; padding: 12px; margin-top: 8px; }
</style>