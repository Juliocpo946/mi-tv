<script setup>
import RemoteControl from './components/RemoteControl.vue'
import NowPlaying from './components/NowPlaying.vue'
import ChannelList from './components/ChannelList.vue'
import { useTV } from './composables/useTV'

const {
  current, programs, now, search, filter, categories, error, visible,
  isFav, play, step, pause, press, toggle,
} = useTV()
</script>

<template>
  <main>
    <p v-if="error" class="error" role="alert">{{ error }}</p>

    <RemoteControl @press="press" @step="step" @pause="pause" />
    <NowPlaying :current="current" :programs="programs" :now="now" />

    <header>
      <input v-model="search" placeholder="Buscar nombre o número" aria-label="Buscar canal" />
      <select v-model="filter" aria-label="Filtrar canales">
        <option value="all">Todos los canales</option>
        <option value="favorites">★ Favoritos</option>
        <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
      </select>
    </header>

    <ChannelList
      :channels="visible"
      :is-fav="isFav"
      :current-id="current?.id"
      @play="play"
      @toggle="toggle"
    />
  </main>
</template>

<style scoped>
main { max-width: 480px; margin: auto; padding: 12px; }
header { position: sticky; top: 0; background: var(--bg); padding: 8px 0; display: grid; gap: 8px; }
input, select { width: 100%; box-sizing: border-box; }
select { font: inherit; color: var(--text); background: var(--panel); border: 1px solid var(--line); border-radius: 8px; padding: 12px; }
.error { position: fixed; top: 8px; left: 12px; right: 12px; z-index: 1; margin: 0; padding: 12px; background: #821414; border-radius: 8px; }
</style>