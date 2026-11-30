import api from "@/lib/api"
import { defineStore } from "pinia"
import { ref } from "vue"

export interface Link {
  id: number
  slug: string
  url: string
  is_active: boolean
  is_locked: boolean
  // Wrong-password attempts in roughly the last 24h (resets on server restart).
  failed_unlocks_24h: number
  last_failed_unlock_at: string | null
  created_at: string
  updated_at: string
}

export const useLinksStore = defineStore("links", () => {
  const links = ref<Link[]>([])
  const total = ref(0)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchLinks = async (
    params: {
      page?: number
      page_size?: number
      sort_by?: string
      sort_order?: "asc" | "desc"
      keyword?: string
      is_active?: boolean
    } = {},
  ) => {
    loading.value = true
    error.value = null
    try {
      const response = await api.get("/links", { params })
      links.value = response.data.links || []
      total.value = response.data.total || 0
    } catch (err: any) {
      error.value = err.message || "Failed to fetch links"
      console.error(err)
    } finally {
      loading.value = false
    }
  }

  // A non-empty password locks the link.
  const createLink = async (slug: string, url: string, password?: string) => {
    await api.post("/links", password ? { slug, url, password } : { slug, url })
  }

  // password: omitted keeps the current lock, "" removes it, any other value sets it.
  const updateLink = async (slug: string, data: { url?: string; is_active?: boolean; password?: string }) => {
    await api.patch(`/links/${slug}`, data)
  }

  const deleteLink = async (slug: string) => {
    loading.value = true
    error.value = null
    try {
      await api.delete(`/links/${slug}`)
    } catch (err: any) {
      error.value = err.message || "Failed to delete link"
      throw err
    } finally {
      loading.value = false
    }
  }

  return {
    links,
    total,
    loading,
    error,
    fetchLinks,
    createLink,
    updateLink,
    deleteLink,
  }
})
