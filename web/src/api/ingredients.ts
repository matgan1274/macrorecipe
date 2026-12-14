import { apiFetch } from './client'
import type { Ingredient, Page, PendingIngredient } from './types'

export interface IngredientPayload {
  name: string
  protein: number
  fat: number
  carbohydrates: number
}

export function listIngredients(
  params: { page?: number; limit?: number; query?: string } = {},
): Promise<Page<Ingredient>> {
  const sp = new URLSearchParams()
  if (params.page) sp.set('page', String(params.page))
  if (params.limit) sp.set('limit', String(params.limit))
  if (params.query?.trim()) sp.set('query', params.query.trim())
  const qs = sp.toString()
  return apiFetch<Page<Ingredient>>(`/api/ingredients${qs ? `?${qs}` : ''}`)
}

export function createIngredient(payload: IngredientPayload): Promise<Ingredient> {
  return apiFetch<Ingredient>('/api/admin/ingredients', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function updateIngredient(id: string, payload: IngredientPayload): Promise<Ingredient> {
  return apiFetch<Ingredient>(`/api/admin/ingredients/${id}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  })
}

export function deleteIngredient(id: string): Promise<void> {
  return apiFetch<void>(`/api/admin/ingredients/${id}`, { method: 'DELETE' })
}

export function suggestIngredient(payload: IngredientPayload): Promise<Ingredient> {
  return apiFetch<Ingredient>('/api/ingredients/suggestions', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function listPendingIngredients(
  params: { page?: number; limit?: number } = {},
): Promise<Page<PendingIngredient>> {
  const sp = new URLSearchParams()
  if (params.page) sp.set('page', String(params.page))
  if (params.limit) sp.set('limit', String(params.limit))
  const qs = sp.toString()
  return apiFetch<Page<PendingIngredient>>(`/api/admin/ingredients/pending${qs ? `?${qs}` : ''}`)
}

export function approveIngredient(id: string): Promise<Ingredient> {
  return apiFetch<Ingredient>(`/api/admin/ingredients/${id}/approve`, { method: 'PATCH' })
}
