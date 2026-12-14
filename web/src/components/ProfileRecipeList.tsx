import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { ApiError } from '../api/client'
import { listUserLikes, listUserRecipes } from '../api/users'
import type { RecipeSummary } from '../api/types'
import { RecipeCard } from './RecipeCard'

const PAGE_LIMIT = 12

interface ProfileRecipeListProps {
  userId: string
  kind: 'recipes' | 'likes'
  isOwnProfile: boolean
  onOwnLikeChange?: (delta: number) => void
}

export function ProfileRecipeList({
  userId,
  kind,
  isOwnProfile,
  onOwnLikeChange,
}: ProfileRecipeListProps) {
  const [items, setItems] = useState<RecipeSummary[]>([])
  const [page, setPage] = useState(1)
  const [hasMore, setHasMore] = useState(false)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let active = true
    const fetchPage = kind === 'recipes' ? listUserRecipes : listUserLikes

    fetchPage(userId, { page: 1, limit: PAGE_LIMIT })
      .then((res) => {
        if (!active) return
        setItems(res.items)
        setPage(res.page)
        setHasMore(res.has_more)
        setError(null)
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load recipes.')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [userId, kind])

  async function handleLoadMore() {
    if (loadingMore || !hasMore) return
    setLoadingMore(true)
    setError(null)
    try {
      const fetchPage = kind === 'recipes' ? listUserRecipes : listUserLikes
      const res = await fetchPage(userId, { page: page + 1, limit: PAGE_LIMIT })
      setItems((prev) => [...prev, ...res.items])
      setPage(res.page)
      setHasMore(res.has_more)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to load more recipes.')
    } finally {
      setLoadingMore(false)
    }
  }

  if (loading) {
    return (
      <div className="flex justify-center py-12">
        <span className="loading loading-spinner loading-md text-primary" aria-label="Loading" />
      </div>
    )
  }

  if (error) {
    return (
      <div role="alert" className="alert alert-error alert-soft text-sm">
        <span>{error}</span>
      </div>
    )
  }

  if (items.length === 0) {
    return (
      <div className="card bg-base-100 border border-base-300 shadow-sm">
        <div className="card-body items-center text-center py-10">
          <p className="text-base-content/70">
            {kind === 'recipes'
              ? isOwnProfile
                ? "You haven't created any recipes yet."
                : 'No recipes posted yet.'
              : isOwnProfile
                ? "You haven't liked any recipes yet."
                : 'No liked recipes yet.'}
          </p>
          {kind === 'recipes' && isOwnProfile && (
            <Link to="/recipes/new" className="btn btn-primary btn-sm mt-2">
              Create your first recipe
            </Link>
          )}
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
        {items.map((recipe) => (
          <RecipeCard
            key={recipe.id}
            recipe={recipe}
            onLikeChange={
              isOwnProfile && onOwnLikeChange
                ? (_id, liked) => onOwnLikeChange(liked ? 1 : -1)
                : undefined
            }
          />
        ))}
      </div>

      {hasMore && (
        <div className="flex justify-center">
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
    </div>
  )
}
