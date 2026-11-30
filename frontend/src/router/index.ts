import StatusView from "@/views/StatusView.vue"
import UnlockView from "@/views/UnlockView.vue"
import { createRouter, createWebHistory } from "vue-router"

const router = createRouter({
  // History base is "/", not the "/_/" asset base: nginx also serves this app
  // as the error page for any URL (e.g. a missing slug like "/abc").
  history: createWebHistory("/"),
  routes: [
    {
      path: "/_/unlock/:slug",
      name: "unlock",
      component: UnlockView,
      props: true,
    },
    {
      path: "/:pathMatch(.*)*",
      name: "status",
      component: StatusView,
    },
  ],
})

export default router
