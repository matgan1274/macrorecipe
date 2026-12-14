import { useEffect, useState } from 'react'
import { Check, Pencil, Plus, Search, ShieldCheck, Trash2 } from 'lucide-react'
import { ApiError } from '../api/client'
import {
  approveIngredient,
  deleteIngredient,
  listIngredients,
  listPendingIngredients,
} from '../api/ingredients'
import type { Ingredient, PendingIngredient } from '../api/types'
import { ConfirmModal } from '../components/ConfirmModal'
import { IngredientFormModal } from '../components/IngredientFormModal'

const PAGE_LIMIT = 15

type AdminTab = 'approved' | 'pending'

function fmt(n: number): string {
  return Number.isInteger(n) ? String(n) : n.toFixed(1).replace(/\.0$/, '')
}

export function AdminIngredientsPage() {
  const [tab, setTab] = useState<AdminTab>('approved')
  const [searchInput, setSearchInput] = useState('')
  const [debouncedQuery, setDebouncedQuery] = useState('')
  const [reloadTick, setReloadTick] = useState(0)

  const [items, setItems] = useState<Ingredient[]>([])
  const [pendingItems, setPendingItems] = useState<PendingIngredient[]>([])
  const [page, setPage] = useState(1)
  const [hasMore, setHasMore] = useState(false)
  const [loadedKey, setLoadedKey] = useState<string | null>(null)
  const [loadingMore, setLoadingMore] = useState(false)
  const [approvingId, setApprovingId] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const [modalMode, setModalMode] = useState<'closed' | 'create' | 'edit'>('closed')
  const [editingItem, setEditingItem] = useState<Ingredient | null>(null)
  const [toDelete, setToDelete] = useState<Ingredient | null>(null)
  const [deleting, setDeleting] = useState(false)

  useEffect(() => {
    const id = setTimeout(() => setDebouncedQuery(searchInput.trim()), 250)
    return () => clearTimeout(id)
  }, [searchInput])

  const requestKey = `${tab}|${tab === 'approved' ? debouncedQuery : ''}|${reloadTick}`
  const loading = loadedKey !== requestKey

  useEffect(() => {
    let active = true
    const req =
      tab === 'approved'
        ? listIngredients({ page: 1, limit: PAGE_LIMIT, query: debouncedQuery }).then((res) => {
            if (!active) return
            setItems(res.items)
            setPage(res.page)
            setHasMore(res.has_more)
          })
        : listPendingIngredients({ page: 1, limit: PAGE_LIMIT }).then((res) => {
            if (!active) return
            setPendingItems(res.items)
            setPage(res.page)
            setHasMore(res.has_more)
          })

    req
      .then(() => {
        if (active) setError(null)
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load ingredients.')
      })
      .finally(() => {
        if (active) setLoadedKey(requestKey)
      })

    return () => {
      active = false
    }
  }, [tab, debouncedQuery, requestKey])

  async function handleLoadMore() {
    if (loadingMore || !hasMore) return
    setLoadingMore(true)
    setError(null)
    try {
      if (tab === 'approved') {
        const res = await listIngredients({
          page: page + 1,
          limit: PAGE_LIMIT,
          query: debouncedQuery,
        })
        setItems((prev) => [...prev, ...res.items])
        setPage(res.page)
        setHasMore(res.has_more)
      } else {
        const res = await listPendingIngredients({ page: page + 1, limit: PAGE_LIMIT })
        setPendingItems((prev) => [...prev, ...res.items])
        setPage(res.page)
        setHasMore(res.has_more)
      }
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to load more ingredients.')
    } finally {
      setLoadingMore(false)
    }
  }

  async function handleApprove(item: PendingIngredient) {
    if (approvingId) return
    setApprovingId(item.id)
    setError(null)
    try {
      await approveIngredient(item.id)
      setPendingItems((prev) => prev.filter((p) => p.id !== item.id))
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Could not approve suggestion.')
    } finally {
      setApprovingId(null)
    }
  }

  async function handleConfirmDelete() {
    if (!toDelete || deleting) return
    setDeleting(true)
    setError(null)
    try {
      await deleteIngredient(toDelete.id)
      if (tab === 'approved') {
        setItems((prev) => prev.filter((item) => item.id !== toDelete.id))
      } else {
        setPendingItems((prev) => prev.filter((item) => item.id !== toDelete.id))
      }
      setToDelete(null)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Could not delete ingredient.')
      setToDelete(null)
    } finally {
      setDeleting(false)
    }
  }

  function openCreate() {
    setEditingItem(null)
    setModalMode('create')
  }

  function openEdit(item: Ingredient) {
    setEditingItem(item)
    setModalMode('edit')
  }

  function closeModal() {
    setModalMode('closed')
    setEditingItem(null)
  }

  function handleSaved() {
    closeModal()
    setReloadTick((t) => t + 1)
  }

  const activeItems = tab === 'approved' ? items : pendingItems

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <div className="inline-flex items-center gap-1.5 text-xs font-medium text-primary uppercase tracking-wide mb-1">
            <ShieldCheck className="size-3.5" />
            Admin
          </div>
          <h1 className="text-2xl font-bold">Ingredient Database</h1>
          <p className="text-sm text-base-content/70">
            Manage shared ingredients, review user suggestions, and edit per-100g macros.
          </p>
        </div>

        <button type="button" onClick={openCreate} className="btn btn-primary btn-sm">
          <Plus className="size-4" />
          Add Ingredient
        </button>
      </div>

      <div role="tablist" className="tabs tabs-box bg-base-100 border border-base-300 p-1 max-w-sm">
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'approved'}
          onClick={() => setTab('approved')}
          className={`tab flex-1 ${tab === 'approved' ? 'tab-active font-medium' : ''}`}
        >
          Ingredients
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'pending'}
          onClick={() => setTab('pending')}
          className={`tab flex-1 ${tab === 'pending' ? 'tab-active font-medium' : ''}`}
        >
          Suggestions
        </button>
      </div>

      <section className="card bg-base-100 border border-base-300 shadow-sm">
        <div className="card-body p-4 gap-4">
          {tab === 'approved' && (
            <label className="input w-full max-w-md">
              <Search className="size-4 text-base-content/50" />
              <input
                type="search"
                placeholder="Search ingredients..."
                aria-label="Search ingredients"
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
              />
            </label>
          )}

          {error && (
            <div role="alert" className="alert alert-error alert-soft text-sm">
              <span>{error}</span>
            </div>
          )}

          {loading ? (
            <div className="flex justify-center py-12">
              <span
                className="loading loading-spinner loading-md text-primary"
                aria-label="Loading"
              />
            </div>
          ) : activeItems.length === 0 ? (
            <p className="text-sm text-base-content/60 py-8 text-center">
              {tab === 'pending'
                ? 'No pending ingredient suggestions.'
                : debouncedQuery
                  ? `No ingredients matching "${debouncedQuery}".`
                  : 'No ingredients in the database yet.'}
            </p>
          ) : (
            <>
              <div className="overflow-x-auto">
                <table className="table table-sm">
                  <thead>
                    <tr>
                      <th>Name</th>
                      {tab === 'pending' && <th>Suggested by</th>}
                      <th className="text-right">Calories / 100g</th>
                      <th className="text-right">Protein</th>
                      <th className="text-right">Fat</th>
                      <th className="text-right">Carbs</th>
                      <th className="text-right w-28">Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    {tab === 'approved'
                      ? items.map((ing) => {
                          const kcal = Math.round(
                            4 * ing.protein + 9 * ing.fat + 4 * ing.carbohydrates,
                          )
                          return (
                            <tr key={ing.id}>
                              <td className="font-medium">{ing.name}</td>
                              <td className="text-right">{kcal} kcal</td>
                              <td className="text-right">{fmt(ing.protein)} g</td>
                              <td className="text-right">{fmt(ing.fat)} g</td>
                              <td className="text-right">{fmt(ing.carbohydrates)} g</td>
                              <td className="text-right">
                                <div className="inline-flex items-center gap-1">
                                  <button
                                    type="button"
                                    onClick={() => openEdit(ing)}
                                    className="btn btn-ghost btn-xs"
                                    aria-label={`Edit ${ing.name}`}
                                  >
                                    <Pencil className="size-3.5" />
                                  </button>
                                  <button
                                    type="button"
                                    onClick={() => setToDelete(ing)}
                                    className="btn btn-ghost btn-xs text-error"
                                    aria-label={`Delete ${ing.name}`}
                                  >
                                    <Trash2 className="size-3.5" />
                                  </button>
                                </div>
                              </td>
                            </tr>
                          )
                        })
                      : pendingItems.map((ing) => {
                          const kcal = Math.round(
                            4 * ing.protein + 9 * ing.fat + 4 * ing.carbohydrates,
                          )
                          return (
                            <tr key={ing.id}>
                              <td className="font-medium">{ing.name}</td>
                              <td className="text-base-content/70">
                                {ing.suggested_by_username ?? 'Deleted user'}
                              </td>
                              <td className="text-right">{kcal} kcal</td>
                              <td className="text-right">{fmt(ing.protein)} g</td>
                              <td className="text-right">{fmt(ing.fat)} g</td>
                              <td className="text-right">{fmt(ing.carbohydrates)} g</td>
                              <td className="text-right">
                                <div className="inline-flex items-center gap-1">
                                  <button
                                    type="button"
                                    onClick={() => handleApprove(ing)}
                                    disabled={approvingId === ing.id}
                                    className="btn btn-ghost btn-xs text-success"
                                    aria-label={`Approve ${ing.name}`}
                                  >
                                    <Check className="size-3.5" />
                                  </button>
                                  <button
                                    type="button"
                                    onClick={() => openEdit(ing)}
                                    className="btn btn-ghost btn-xs"
                                    aria-label={`Edit ${ing.name}`}
                                  >
                                    <Pencil className="size-3.5" />
                                  </button>
                                  <button
                                    type="button"
                                    onClick={() => setToDelete(ing)}
                                    className="btn btn-ghost btn-xs text-error"
                                    aria-label={`Reject ${ing.name}`}
                                  >
                                    <Trash2 className="size-3.5" />
                                  </button>
                                </div>
                              </td>
                            </tr>
                          )
                        })}
                  </tbody>
                </table>
              </div>

              {hasMore && (
                <div className="flex justify-center pt-2">
                  <button
                    type="button"
                    onClick={handleLoadMore}
                    disabled={loadingMore}
                    className="btn btn-outline btn-sm"
                  >
                    {loadingMore && <span className="loading loading-spinner loading-xs" />}
                    {loadingMore ? 'Loading...' : 'Load more'}
                  </button>
                </div>
              )}
            </>
          )}
        </div>
      </section>

      {modalMode !== 'closed' && (
        <IngredientFormModal
          key={editingItem?.id ?? 'new'}
          ingredient={editingItem}
          onSaved={handleSaved}
          onCancel={closeModal}
        />
      )}

      <ConfirmModal
        open={toDelete !== null}
        title={tab === 'pending' ? 'Reject suggestion?' : 'Delete ingredient?'}
        message={
          toDelete
            ? tab === 'pending'
              ? `"${toDelete.name}" will be rejected and removed from the suggestions queue.`
              : `"${toDelete.name}" will be permanently removed from the ingredient database.`
            : ''
        }
        confirmLabel={tab === 'pending' ? 'Reject' : 'Delete'}
        busy={deleting}
        onConfirm={handleConfirmDelete}
        onCancel={() => setToDelete(null)}
      />
    </div>
  )
}
