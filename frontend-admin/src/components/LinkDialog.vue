<script setup lang="ts">
import { Button } from "@/components/ui/button"
import { Dialog, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { useAppHaptics } from "@/composables/useAppHaptics"
import { type Link, useLinksStore } from "@/stores/links"
import { Eye, EyeOff } from "lucide-vue-next"
import { computed, ref, watch } from "vue"
import { toast } from "vue-sonner"

const { hapticError, hapticSuccess } = useAppHaptics()

const props = defineProps<{
  open: boolean
  linkToEdit?: Link | null
}>()

const emit = defineEmits<{
  (e: "update:open", value: boolean): void
  (e: "saved"): void
}>()

const store = useLinksStore()
const isEditMode = computed(() => !!props.linkToEdit)

const form = ref({
  slug: "",
  url: "",
  is_active: true,
  is_locked: false,
  // Plaintext only lives here while editing; the server stores a hash and
  // never returns it, so this starts empty even for locked links.
  password: "",
})

const isLoading = ref(false)
const errorMessage = ref("")
const showPassword = ref(false)

const wasLocked = computed(() => !!props.linkToEdit?.is_locked)

// Soft hint only: short passwords are allowed, just easier to guess.
const SHORT_PASSWORD_HINT_LENGTH = 8
const showShortPasswordHint = computed(
  () => form.value.is_locked && form.value.password.length > 0 && form.value.password.length < SHORT_PASSWORD_HINT_LENGTH,
)

// What to send as `password` on update: undefined = keep, "" = remove lock.
const passwordChange = computed<string | undefined>(() => {
  if (!form.value.is_locked) return wasLocked.value ? "" : undefined
  return form.value.password || undefined
})

const formatDateTime = (dateStr: string) =>
  new Date(dateStr).toLocaleString("en-US", { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" })

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    if (props.linkToEdit) {
      form.value = {
        slug: props.linkToEdit.slug,
        url: props.linkToEdit.url,
        is_active: props.linkToEdit.is_active,
        is_locked: props.linkToEdit.is_locked,
        password: "",
      }
    } else {
      form.value = {
        slug: "",
        url: "",
        is_active: true,
        is_locked: false,
        password: "",
      }
    }
    errorMessage.value = ""
    showPassword.value = false
  },
)

const handleSubmit = async () => {
  errorMessage.value = ""

  const slug = form.value.slug.trim()
  const url = form.value.url.trim()

  if (!slug) {
    errorMessage.value = "Slug is required"
    hapticError()
    return
  }

  if (slug.length > 32) {
    errorMessage.value = "Slug must be 32 characters or less"
    hapticError()
    return
  }

  const slugRegex = /^[a-zA-Z0-9-_]+$/
  if (!slugRegex.test(slug)) {
    errorMessage.value = "Slug must contain only letters, numbers, hyphens, and underscores"
    hapticError()
    return
  }

  if (!url) {
    errorMessage.value = "Target URL is required"
    hapticError()
    return
  }

  if (url.length > 2048) {
    errorMessage.value = "Target URL must be 2048 characters or less"
    hapticError()
    return
  }

  try {
    const urlObj = new URL(url)
    if (urlObj.protocol !== "http:" && urlObj.protocol !== "https:") {
      errorMessage.value = "Target URL must start with http:// or https://"
      hapticError()
      return
    }

    const shortBaseUrl = import.meta.env.VITE_SHORT_BASE_URL || "https://example.com"
    try {
      const shortBaseObj = new URL(shortBaseUrl)
      if (urlObj.hostname === shortBaseObj.hostname) {
        errorMessage.value = "Target URL cannot be the same as the shortener domain"
        hapticError()
        return
      }
    } catch (e) {
      console.error("Invalid VITE_SHORT_BASE_URL", e)
    }
  } catch (e) {
    errorMessage.value = "Target URL must be a valid URL"
    hapticError()
    return
  }

  // Locking a link that has no password yet requires one; an already-locked
  // link may leave the field blank to keep its current password.
  if (form.value.is_locked && !wasLocked.value && !form.value.password) {
    errorMessage.value = "Enter a password to lock this link"
    hapticError()
    return
  }

  isLoading.value = true
  try {
    if (isEditMode.value) {
      await store.updateLink(props.linkToEdit!.slug, {
        url: url,
        is_active: form.value.is_active,
        password: passwordChange.value,
      })
    } else {
      await store.createLink(slug, url, form.value.is_locked ? form.value.password : undefined)
    }
    toast.success(isEditMode.value ? "Link updated successfully" : "Link created successfully")
    emit("saved")
    emit("update:open", false)
    hapticSuccess()
  } catch (e: any) {
    const msg = e.response?.data?.error || e.message || "An error occurred"
    errorMessage.value = msg
    toast.error(msg)
    hapticError()
  } finally {
    isLoading.value = false
  }
}

const isUnchanged = computed(() => {
  if (!isEditMode.value || !props.linkToEdit) return false

  return form.value.url.trim() === props.linkToEdit.url && form.value.is_active === props.linkToEdit.is_active && passwordChange.value === undefined
})
</script>

<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogScrollContent class="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>{{ isEditMode ? "Edit Link" : "Create New Link" }}</DialogTitle>
        <DialogDescription>
          {{ isEditMode ? "Make changes to your link here." : "Add a new short link." }}
        </DialogDescription>
      </DialogHeader>

      <div class="grid gap-4 py-4">
        <div class="grid grid-cols-1 sm:grid-cols-4 items-center gap-3 sm:gap-4">
          <Label for="slug" class="text-left sm:text-right">Slug</Label>
          <Input id="slug" v-model="form.slug" class="sm:col-span-3" :disabled="isEditMode" placeholder="e.g. twitter" />
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-4 items-center gap-3 sm:gap-4">
          <Label for="url" class="text-left sm:text-right">URL</Label>
          <Input id="url" v-model="form.url" class="sm:col-span-3" placeholder="https://example.com" />
        </div>

        <div v-if="isEditMode" class="grid grid-cols-1 sm:grid-cols-4 items-center gap-3 sm:gap-4">
          <Label for="active" class="text-left sm:text-right">Active</Label>
          <div class="sm:col-span-3 flex items-center space-x-2">
            <Switch id="active" v-model="form.is_active" />
            <span class="text-sm text-muted-foreground">{{ form.is_active ? "Enabled" : "Disabled" }}</span>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-4 items-center gap-3 sm:gap-4">
          <Label for="locked" class="text-left sm:text-right">Password</Label>
          <div class="sm:col-span-3 flex items-center space-x-2">
            <Switch id="locked" v-model="form.is_locked" />
            <span class="text-sm text-muted-foreground">{{ form.is_locked ? "Locked" : "Not locked" }}</span>
          </div>
        </div>

        <div v-if="form.is_locked" class="grid grid-cols-1 sm:grid-cols-4 items-start gap-3 sm:gap-4">
          <div class="hidden sm:block" />
          <div class="sm:col-span-3 grid gap-1.5">
            <div class="relative">
              <!-- new-password stops the browser from autofilling the admin's own saved password. -->
              <Input
                id="password"
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="new-password"
                class="pr-9"
                :placeholder="wasLocked ? 'Leave blank to keep current password' : 'Password visitors must enter'"
                aria-label="Link password"
              />
              <button
                type="button"
                class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                :aria-label="showPassword ? 'Hide password' : 'Show password'"
                @click="showPassword = !showPassword"
              >
                <component :is="showPassword ? EyeOff : Eye" class="h-4 w-4" />
              </button>
            </div>
            <p v-if="showShortPasswordHint" class="text-xs text-muted-foreground">Short passwords are easier to guess.</p>
            <p v-if="isEditMode && wasLocked && linkToEdit && linkToEdit.failed_unlocks_24h > 0" class="text-xs text-destructive">
              {{ linkToEdit.failed_unlocks_24h }} failed unlock attempt{{ linkToEdit.failed_unlocks_24h === 1 ? "" : "s" }} in the last 24h<template
                v-if="linkToEdit.last_failed_unlock_at"
                >, latest {{ formatDateTime(linkToEdit.last_failed_unlock_at) }}</template
              >.
            </p>
          </div>
        </div>

        <div v-if="errorMessage" class="text-red-500 text-sm font-medium text-center">
          {{ errorMessage }}
        </div>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="$emit('update:open', false)">Cancel</Button>
        <Button type="submit" @click="handleSubmit" :disabled="isLoading || isUnchanged">
          {{ isLoading ? "Saving..." : "Save changes" }}
        </Button>
      </DialogFooter>
    </DialogScrollContent>
  </Dialog>
</template>
