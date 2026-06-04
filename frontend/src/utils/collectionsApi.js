import { api } from '@/stores/api'

/**
 * Expected backend routes (align with your Go router):
 *
 * collections (current user implied by Bearer token):
 * - GET    /v1/collections
 * - GET    /v1/collections/:collectionId
 * - POST   /v1/collections           body: { name, description? }
 * - PATCH  /v1/collections/:collectionId   body: { name?, description? }
 * - DELETE /v1/collections/:collectionId
 *
 * collection_words (junction: which words belong to a collection):
 * - GET    /v1/collections/:collectionId/words
 * - POST   /v1/collections/:collectionId/words   body: { word_id }
 * - DELETE /v1/collections/:collectionId/words/:wordId
 */

/**
 * @param {unknown} data
 * @returns {object[]}
 */
export function normalizeCollectionsList(data) {
  if (data == null) return []
  if (Array.isArray(data)) return data
  if (Array.isArray(data.collections)) return data.collections
  if (Array.isArray(data.items)) return data.items
  if (Array.isArray(data.results)) return data.results
  return []
}

/**
 * @param {unknown} data
 * @returns {object[]}
 */
export function normalizeCollectionWordsList(data) {
  if (data == null) return []
  if (Array.isArray(data)) return data
  if (Array.isArray(data.words)) return data.words
  if (Array.isArray(data.collection_words)) return data.collection_words
  if (Array.isArray(data.items)) return data.items
  if (Array.isArray(data.results)) return data.results
  return []
}

function collectionPath(collectionId) {
  return `/v1/collections/${encodeURIComponent(String(collectionId))}`
}

/** @returns {Promise<object[]>} */
export async function fetchCollections() {
  const res = await api.get('/v1/collections')
  return normalizeCollectionsList(res)
}

/** @returns {Promise<object>} */
export async function fetchCollection(collectionId) {
  return api.get(collectionPath(collectionId))
}

/**
 * @param {{ name: string, description?: string }} payload
 * @returns {Promise<object>}
 */
export async function createCollection(payload) {
  return api.post('/v1/collections', {
    name: payload.name,
    description: payload.description ?? '',
  })
}

/**
 * @param {number|string} collectionId
 * @param {{ name?: string, description?: string }} payload
 * @returns {Promise<object>}
 */
export async function updateCollection(collectionId, payload) {
  return api.patch(collectionPath(collectionId), payload)
}

/** @param {number|string} collectionId */
export async function deleteCollection(collectionId) {
  return api.delete(collectionPath(collectionId))
}

/** @returns {Promise<object[]>} */
export async function fetchCollectionWords(collectionId) {
  const res = await api.get(`${collectionPath(collectionId)}/words`)
  return normalizeCollectionWordsList(res)
}

/**
 * @param {number|string} collectionId
 * @param {number|string} wordId
 */
export async function addWordToCollection(collectionId, wordId) {
  await api.post(`${collectionPath(collectionId)}/words`, {
    word_id: Number(wordId),
  })
}

/**
 * @param {number|string} collectionId
 * @param {number|string} wordId
 */
export async function removeWordFromCollection(collectionId, wordId) {
  await api.delete(
    `${collectionPath(collectionId)}/words/${encodeURIComponent(String(wordId))}`
  )
}
