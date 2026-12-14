import { useEffect, useState } from 'react'
import { ArrowLeft, Calendar, Settings } from 'lucide-react'
import { Link, useParams } from 'react-router'
import { ApiError } from '../api/client'
import { getUserProfile } from '../api/users'
import type { UserPublicProfile } from '../api/types'
import { Avatar } from '../components/Avatar'
import { FollowButton } from '../components/FollowButton'
import { ProfileFollowList } from '../components/ProfileFollowList'
import { ProfileRecipeList } from '../components/ProfileRecipeList'
import { useAuth } from '../context/useAuth'

type ProfileTab = 'recipes' | 'likes' | 'followers' | 'following'

function formatJoined(iso: string): string {
  return new Date(iso).toLocaleDateString(undefined, {
    year: 'numeric',
    month: 'long',
  })
}

export function ProfilePage() {
  const { id } = useParams<{ id: string }>()
  const { user } = useAuth()

  const [profile, setProfile] = useState<UserPublicProfile | null>(null)
  const [loadedId, setLoadedId] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [notFound, setNotFound] = useState(false)
  const [tab, setTab] = useState<ProfileTab>('recipes')

  const loading = Boolean(id) && loadedId !== id

  useEffect(() => {
    if (!id) return
    let active = true

    getUserProfile(id)
      .then((data) => {
        if (!active) return
        setProfile(data)
        setTab('recipes')
        setError(null)
        setNotFound(false)
      })
      .catch((err: unknown) => {
        if (!active) return
        if (err instanceof ApiError && err.status === 404) {
          setNotFound(true)
          setError(null)
        } else {
          setNotFound(false)
          setError(err instanceof ApiError ? err.message : 'Failed to load profile.')
        }
      })
      .finally(() => {
        if (active) setLoadedId(id)
      })

    return () => {
      active = false
    }
  }, [id])

  if (loading) {
    return (
      <div className="flex justify-center py-20">
        <span className="loading loading-spinner loading-lg text-primary" aria-label="Loading" />
      </div>
    )
  }

  if (notFound) {
    return (
      <div className="card bg-base-100 border border-base-300 shadow-sm max-w-lg mx-auto">
        <div className="card-body items-center text-center py-12">
          <h1 className="card-title text-2xl">User not found</h1>
          <p className="text-base-content/70">This account does not exist or was deleted.</p>
          <Link to="/" className="btn btn-primary btn-sm mt-2">
            Back to Explore
          </Link>
        </div>
      </div>
    )
  }

  if (error || !profile) {
    return (
      <div className="space-y-4">
        <div role="alert" className="alert alert-error alert-soft">
          <span>{error ?? 'Could not load profile.'}</span>
        </div>
        <Link to="/" className="btn btn-ghost btn-sm">
          <ArrowLeft className="size-4" />
          Back to Explore
        </Link>
      </div>
    )
  }

  const isOwnProfile = user?.id === profile.id

  function handleProfileFollowChange(nextFollowed: boolean) {
    setProfile((cur) => {
      if (!cur) return null
      return {
        ...cur,
        followed_by_me: nextFollowed,
        followers_count: Math.max(0, cur.followers_count + (nextFollowed ? 1 : -1)),
      }
    })
  }

  function handleOwnFollowingDelta(delta: number) {
    if (!isOwnProfile) return
    setProfile((cur) =>
      cur ? { ...cur, following_count: Math.max(0, cur.following_count + delta) } : null,
    )
  }

  function handleOwnLikesDelta(delta: number) {
    if (!isOwnProfile) return
    setProfile((cur) =>
      cur ? { ...cur, likes_count: Math.max(0, cur.likes_count + delta) } : null,
    )
  }

  const tabs: { id: ProfileTab; label: string; count?: number }[] = [
    { id: 'recipes', label: 'Recipes', count: profile.recipes_count },
    { id: 'likes', label: 'Liked', count: profile.likes_count },
    { id: 'followers', label: 'Followers', count: profile.followers_count },
    { id: 'following', label: 'Following', count: profile.following_count },
  ]

  return (
    <div className="space-y-6">
      <section className="card bg-base-100 border border-base-300 shadow-sm">
        <div className="card-body flex-col sm:flex-row sm:items-center justify-between gap-6">
          <div className="flex items-center gap-4 min-w-0">
            <Avatar username={profile.username} avatarUrl={profile.avatar_url} size="lg" />
            <div className="min-w-0 space-y-1">
              <h1 className="text-2xl font-bold truncate">{profile.username}</h1>
              <p className="inline-flex items-center gap-1.5 text-sm text-base-content/60">
                <Calendar className="size-4" />
                Joined {formatJoined(profile.created_at)}
              </p>
              <div className="flex flex-wrap gap-4 pt-1 text-sm">
                <button
                  type="button"
                  onClick={() => setTab('recipes')}
                  className="hover:link text-left"
                >
                  <span className="font-semibold">{profile.recipes_count}</span>{' '}
                  <span className="text-base-content/70">
                    {profile.recipes_count === 1 ? 'recipe' : 'recipes'}
                  </span>
                </button>
                <button
                  type="button"
                  onClick={() => setTab('followers')}
                  className="hover:link text-left"
                >
                  <span className="font-semibold">{profile.followers_count}</span>{' '}
                  <span className="text-base-content/70">
                    {profile.followers_count === 1 ? 'follower' : 'followers'}
                  </span>
                </button>
                <button
                  type="button"
                  onClick={() => setTab('following')}
                  className="hover:link text-left"
                >
                  <span className="font-semibold">{profile.following_count}</span>{' '}
                  <span className="text-base-content/70">following</span>
                </button>
              </div>
            </div>
          </div>

          <div className="shrink-0">
            {isOwnProfile ? (
              <Link to="/settings" className="btn btn-outline btn-sm">
                <Settings className="size-4" />
                Edit Profile
              </Link>
            ) : (
              <FollowButton
                targetUserId={profile.id}
                followed={profile.followed_by_me}
                onChange={handleProfileFollowChange}
              />
            )}
          </div>
        </div>
      </section>

      <div role="tablist" className="tabs tabs-box bg-base-100 border border-base-300 p-1">
        {tabs.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            onClick={() => setTab(t.id)}
            className={`tab flex-1 gap-1.5 px-2 text-xs sm:text-sm whitespace-nowrap ${
              tab === t.id ? 'tab-active font-medium' : ''
            }`}
          >
            <span>{t.label}</span>
            {t.count !== undefined && (
              <span className="hidden sm:inline-flex badge badge-xs bg-base-200 text-base-content border-base-300">
                {t.count}
              </span>
            )}
          </button>
        ))}
      </div>

      {tab === 'recipes' || tab === 'likes' ? (
        <ProfileRecipeList
          key={`${profile.id}:${tab}`}
          userId={profile.id}
          kind={tab}
          isOwnProfile={isOwnProfile}
          onOwnLikeChange={handleOwnLikesDelta}
        />
      ) : (
        <ProfileFollowList
          key={`${profile.id}:${tab}`}
          userId={profile.id}
          kind={tab}
          onOwnFollowingChange={handleOwnFollowingDelta}
        />
      )}
    </div>
  )
}
