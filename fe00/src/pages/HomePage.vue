<script setup lang="ts">
import { onMounted } from 'vue'
import { PhRocketLaunch } from '@phosphor-icons/vue'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const w = window

const colors = [
  'from-blue-500 to-blue-600',
  'from-purple-500 to-purple-600',
  'from-green-500 to-green-600',
  'from-orange-500 to-orange-600',
  'from-pink-500 to-pink-600',
  'from-teal-500 to-teal-600',
  'from-indigo-500 to-indigo-600',
  'from-red-500 to-red-600',
]

const getColor = (index: number) => colors[index % colors.length]

onMounted(() => {
  authStore.fetchMe()
})
</script>

<template>
  <div>
    <h1 class="text-2xl font-bold text-gray-900 mb-6">Dashboard</h1>

    <div v-if="authStore.applications.length === 0" class="text-center py-12">
      <p class="text-gray-500">Tidak ada aplikasi yang tersedia.</p>
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
      <div
        v-for="(app, index) in authStore.applications"
        :key="app.id"
        class="group cursor-pointer rounded-xl shadow-md hover:shadow-xl transition-all duration-300 overflow-hidden bg-white"
        @click="w.location.href = app.url"
      >
        <div
          class="h-24 bg-gradient-to-br flex items-center justify-center"
          :class="getColor(index)"
        >
          <PhRocketLaunch class="w-12 h-12 text-white/80 group-hover:scale-110 transition-transform duration-300" />
        </div>
        <div class="p-4">
          <h3 class="text-base font-semibold text-gray-800 group-hover:text-blue-600 transition-colors">
            {{ app.name }}
          </h3>
          <p class="text-xs text-gray-500 mt-1 truncate">{{ app.url }}</p>
        </div>
      </div>
    </div>
  </div>
</template>
