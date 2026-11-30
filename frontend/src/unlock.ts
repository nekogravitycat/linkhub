import { unlock } from "./lib/api"

// nginx serves this page in place of a locked link, so the URL is /<slug>.
const slug = location.pathname.slice(1)

// nginx refills one unlock attempt every 12s (5 per minute); wait a bit longer.
const RATE_LIMIT_WAIT_SECONDS = 15

const byId = <T extends HTMLElement>(id: string) => document.getElementById(id) as T
const form = byId<HTMLFormElement>("unlock-form")
const input = byId<HTMLInputElement>("password")
const toggle = byId<HTMLButtonElement>("toggle-password")
const submit = byId<HTMLButtonElement>("submit")
const errorText = byId<HTMLParagraphElement>("password-error")
const icon = (name: string) => document.querySelector(`[data-icon="${name}"]`)!
const submitLabel = submit.querySelector("[data-label]")!

const state = { submitting: false, error: "", retryIn: 0 }
let cooldownTimer: ReturnType<typeof setInterval> | undefined

const canSubmit = () => input.value.length > 0 && !state.submitting && state.retryIn === 0

function render() {
  input.disabled = state.submitting
  submit.disabled = !canSubmit()
  icon("spinner").toggleAttribute("hidden", !state.submitting)
  submitLabel.textContent = state.submitting ? "Checking…" : "Continue"
  errorText.textContent = state.error + (state.retryIn > 0 ? ` Try again in ${state.retryIn}s.` : "")
  if (state.error) input.setAttribute("aria-invalid", "true")
  else input.removeAttribute("aria-invalid")
}

function startCooldown() {
  state.retryIn = RATE_LIMIT_WAIT_SECONDS
  clearInterval(cooldownTimer)
  cooldownTimer = setInterval(() => {
    state.retryIn -= 1
    if (state.retryIn <= 0) {
      state.retryIn = 0
      state.error = ""
      clearInterval(cooldownTimer)
      render()
      input.focus()
      return
    }
    render()
  }, 1000)
}

toggle.addEventListener("click", () => {
  const show = input.type === "password"
  input.type = show ? "text" : "password"
  toggle.setAttribute("aria-label", show ? "Hide password" : "Show password")
  icon("show").toggleAttribute("hidden", show)
  icon("hide").toggleAttribute("hidden", !show)
})

input.addEventListener("input", render)

form.addEventListener("submit", async (event) => {
  event.preventDefault()
  if (!canSubmit()) return

  state.submitting = true
  state.error = ""
  render()

  const result = await unlock(slug, input.value)

  switch (result.kind) {
    case "ok":
      // replace(): keep this form out of history, so Back skips it.
      // Leave the spinner on while the browser navigates away.
      location.replace(result.url)
      return
    case "not-found":
      // The link was removed or deactivated meanwhile; reloading shows
      // whatever the short link is now (usually the 404 page).
      location.reload()
      return
    case "wrong-password":
      state.error = "Incorrect password."
      input.value = ""
      break
    case "rate-limited":
      state.error = "Too many attempts."
      startCooldown()
      break
    case "error":
      state.error = "Something went wrong. Please try again."
      break
  }

  state.submitting = false
  render()
  input.focus()
})

render()
