<script setup lang="ts">
import NotFound from "@/components/NotFound.vue"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { unlock } from "@/lib/api"
import { Eye, EyeOff, LoaderCircle, LockKeyhole } from "@lucide/vue"
import { computed, nextTick, onMounted, onUnmounted, ref } from "vue"

const props = defineProps<{ slug: string }>()

// Same rule as the backend's ValidateSlug.
const SLUG_PATTERN = /^[a-zA-Z0-9_-]{1,32}$/

// nginx refills one unlock attempt every 12s (5 per minute); wait a bit longer.
const RATE_LIMIT_WAIT_SECONDS = 15

const notFound = ref(!SLUG_PATTERN.test(props.slug))
const password = ref("")
const showPassword = ref(false)
const submitting = ref(false)
const errorMessage = ref("")
const retryIn = ref(0)

let cooldownTimer: ReturnType<typeof setInterval> | undefined

const canSubmit = computed(() => password.value.length > 0 && !submitting.value && retryIn.value === 0)

document.title = "Password Required · Linkhub"

const focusPassword = async () => {
  await nextTick()
  document.getElementById("password")?.focus()
}

const startCooldown = () => {
  retryIn.value = RATE_LIMIT_WAIT_SECONDS
  clearInterval(cooldownTimer)
  cooldownTimer = setInterval(() => {
    retryIn.value -= 1
    if (retryIn.value <= 0) {
      retryIn.value = 0
      clearInterval(cooldownTimer)
      errorMessage.value = ""
      focusPassword()
    }
  }, 1000)
}

// The autofocus attribute is not reliable for elements inserted by an SPA.
onMounted(focusPassword)
onUnmounted(() => clearInterval(cooldownTimer))

const handleSubmit = async () => {
  if (!canSubmit.value) return

  submitting.value = true
  errorMessage.value = ""

  const result = await unlock(props.slug, password.value)

  switch (result.kind) {
    case "ok":
      // replace(): keep this form out of history, so Back skips it.
      // Leave the spinner on while the browser navigates away.
      window.location.replace(result.url)
      return
    case "wrong-password":
      errorMessage.value = "Incorrect password."
      password.value = ""
      break
    case "rate-limited":
      errorMessage.value = "Too many attempts."
      startCooldown()
      break
    case "not-found":
      notFound.value = true
      break
    case "error":
      errorMessage.value = "Something went wrong. Please try again."
      break
  }

  submitting.value = false
  focusPassword()
}
</script>

<template>
  <NotFound v-if="notFound" />

  <main v-else class="flex min-h-dvh items-center justify-center p-6">
    <Card class="w-full max-w-sm">
      <CardHeader class="text-center">
        <div class="mx-auto mb-2 flex size-12 items-center justify-center rounded-full bg-muted">
          <LockKeyhole class="size-5 text-muted-foreground" />
        </div>
        <CardTitle class="text-xl">Password Required</CardTitle>
        <CardDescription>This link is protected. Enter the password to continue.</CardDescription>
      </CardHeader>

      <CardContent>
        <form class="grid gap-4" novalidate @submit.prevent="handleSubmit">
          <div class="grid gap-2">
            <Label for="password" class="sr-only">Password</Label>
            <div class="relative">
              <Input
                id="password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                name="password"
                autocomplete="current-password"
                placeholder="Password"
                class="pr-10"
                :disabled="submitting"
                :aria-invalid="errorMessage ? true : undefined"
                aria-describedby="password-error"
              />
              <button
                type="button"
                class="absolute right-0 top-0 flex h-full w-10 items-center justify-center text-muted-foreground hover:text-foreground"
                :aria-label="showPassword ? 'Hide password' : 'Show password'"
                @click="showPassword = !showPassword"
              >
                <component :is="showPassword ? EyeOff : Eye" class="size-4" />
              </button>
            </div>
            <p id="password-error" class="min-h-5 text-sm text-destructive" role="alert" aria-live="polite">
              {{ errorMessage }}<template v-if="retryIn > 0"> Try again in {{ retryIn }}s.</template>
            </p>
          </div>

          <Button type="submit" class="w-full" :disabled="!canSubmit">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ submitting ? "Checking…" : "Continue" }}
          </Button>
        </form>
      </CardContent>
    </Card>
  </main>
</template>
