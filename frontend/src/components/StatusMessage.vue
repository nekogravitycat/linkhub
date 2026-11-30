<script setup lang="ts">
defineProps<{
  code: string
  title: string
  description: string
}>()
</script>

<template>
  <main class="flex min-h-dvh items-center justify-center p-6 text-center">
    <div class="max-w-md">
      <p class="text-7xl font-bold tracking-tight text-muted-foreground/40 sm:text-8xl">{{ code }}</p>
      <h1 class="mt-2 text-2xl font-semibold tracking-tight">{{ title }}</h1>
      <p class="mt-3 text-muted-foreground leading-relaxed">{{ description }}</p>
    </div>
  </main>
</template>
