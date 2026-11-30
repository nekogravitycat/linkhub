<script setup lang="ts">
import StatusMessage from "@/components/StatusMessage.vue"

document.title = "Too Many Requests · Linkhub"
</script>

<template>
  <StatusMessage code="429" title="Too Many Requests" description="You are going a little too fast. Please wait a moment, then try again." />
</template>
