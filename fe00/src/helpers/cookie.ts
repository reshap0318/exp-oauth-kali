const getCookie = <T = unknown>(key: string, defaultValue: T | null = null): T | null => {
  try {
    const match = document.cookie.match(new RegExp(`(^| )${key}=([^;]+)`))
    if (!match) return defaultValue
    const decoded = atob(decodeURIComponent(match[2]))
    return JSON.parse(decoded) as T
  } catch {
    return defaultValue
  }
}

export default {
  getCookie,
}
