<script setup lang="ts">
import StatusMessage from "@/components/StatusMessage.vue"

document.title = "Page Not Found · Linkhub"
</script>

<template>
  <StatusMessage
    code="404"
    title="Page Not Found"
    description="The link you are looking for might have been removed, had its name changed, or is temporarily unavailable."
  />
</template>
