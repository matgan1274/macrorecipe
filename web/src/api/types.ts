export type UserRole = 'user' | 'admin'

export interface Page<T> {
  items: T[]
  page: number
  limit: number
  has_more: boolean
}

export interface Macros {
  calories: number
  protein: number
  fat: number
  carbohydrates: number
}

export interface User {
  id: string
  email: string
  username: string
  role: UserRole
  avatar_url: string | null
  created_at: string
  updated_at: string
}

export interface LoginResponse extends User {
  token: string
}

export interface UserSummary {
  id: string
  username: string
  avatar_url: string | null
}

export interface UserPublicProfile {
  id: string
  username: string
  avatar_url: string | null
  recipes_count: number
  likes_count: number
  followers_count: number
  following_count: number
  followed_by_me: boolean
  created_at: string
}

export interface UserListItem extends UserSummary {
  followed_at: string
  followed_by_me: boolean
}

export interface Ingredient {
  id: string
  name: string
  protein: number
  fat: number
  carbohydrates: number
  created_at: string
  updated_at: string
}

export interface PendingIngredient extends Ingredient {
  suggested_by: string | null
  suggested_by_username: string | null
}

export interface Recipe {
  id: string
  user_id: string
  name: string
  description: string
  instructions: string
  portions: number
  image_url: string | null
  created_at: string
  updated_at: string
}

export interface RecipeIngredientItem {
  recipe_id: string
  ingredient_id: string
  ingredient_name: string
  amount: number
  protein: number
  fat: number
  carbohydrates: number
  created_at: string
  updated_at: string
}

export interface RecipeSummary {
  id: string
  name: string
  description: string
  portions: number
  image_url: string | null
  author: UserSummary
  macros_per_portion: Macros
  likes_count: number
  liked_by_me: boolean
  comments_count: number
  created_at: string
  updated_at: string
}

export interface RecipeDetail extends RecipeSummary {
  instructions: string
  ingredients: RecipeIngredientItem[]
  macros_total: Macros
}

export interface LikedRecipe extends RecipeSummary {
  liked_at: string
}

export interface CommentItem {
  id: string
  user_id: string
  username: string
  avatar_url: string | null
  recipe_id: string
  body: string
  created_at: string
  updated_at: string
}
