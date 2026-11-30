import { createApp } from "vue"

import App from "./App.vue"
import router from "./router"
import "./style.css"

// Follow the system theme. Applied before mount so there is no light flash.
const darkQuery = window.matchMedia("(prefers-color-scheme: dark)")
const applyTheme = () => document.documentElement.classList.toggle("dark", darkQuery.matches)
applyTheme()
darkQuery.addEventListener("change", applyTheme)

createApp(App).use(router).mount("#app")
