/** Backend API origin (scheme + host + optional port); no trailing slash. */
export const config = {
  apiUrl:
    import.meta.env.VITE_API_URL?.replace(/\/$/, '') || 'http://localhost:4000',
}