<script setup lang="ts">
import NotFound from "@/components/NotFound.vue"
import RateLimited from "@/components/RateLimited.vue"
import { documentStatus } from "@/lib/document-status"

// Catch-all route: reached when nginx served this app as an error page.
const status = documentStatus()
</script>

<template>
  <RateLimited v-if="status === 429" />
  <NotFound v-else />
</template>
