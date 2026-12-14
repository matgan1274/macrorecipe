import { useState, type SubmitEvent } from 'react'
import { createPortal } from 'react-dom'
import { ApiError } from '../api/client'
import {
  createIngredient,
  suggestIngredient,
  updateIngredient,
  type IngredientPayload,
} from '../api/ingredients'
import type { Ingredient } from '../api/types'

interface IngredientFormModalProps {
  ingredient: Ingredient | null
  mode?: 'create' | 'edit' | 'suggest'
  initialName?: string
  onSaved: (saved: Ingredient) => void
  onCancel: () => void
}

function formatMacroInput(n: number): string {
  return String(Math.round(n * 100) / 100)
}

export function IngredientFormModal({
  ingredient,
  mode,
  initialName = '',
  onSaved,
  onCancel,
}: IngredientFormModalProps) {
  const resolvedMode = mode ?? (ingredient !== null ? 'edit' : 'create')
  const isEdit = resolvedMode === 'edit' && ingredient !== null
  const isSuggest = resolvedMode === 'suggest'

  const [name, setName] = useState(ingredient?.name ?? initialName)
  const [protein, setProtein] = useState(ingredient ? formatMacroInput(ingredient.protein) : '0')
  const [fat, setFat] = useState(ingredient ? formatMacroInput(ingredient.fat) : '0')
  const [carbohydrates, setCarbohydrates] = useState(
    ingredient ? formatMacroInput(ingredient.carbohydrates) : '0',
  )
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  const pNum = Number(protein)
  const fNum = Number(fat)
  const cNum = Number(carbohydrates)
  const validPreview =
    Number.isFinite(pNum) && Number.isFinite(fNum) && Number.isFinite(cNum)
  const previewKcal = validPreview
    ? Math.round(4 * Math.max(0, pNum) + 9 * Math.max(0, fNum) + 4 * Math.max(0, cNum))
    : 0

  async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    e.stopPropagation()
    setError(null)

    const parsed: IngredientPayload = {
      name: name.trim(),
      protein: Number(protein),
      fat: Number(fat),
      carbohydrates: Number(carbohydrates),
    }

    if (parsed.name.length < 2) {
      setError('Name must be at least 2 characters.')
      return
    }
    for (const [label, val] of [
      ['Protein', parsed.protein],
      ['Fat', parsed.fat],
      ['Carbohydrates', parsed.carbohydrates],
    ] as const) {
      if (!Number.isFinite(val) || val < 0 || val > 100) {
        setError(`${label} must be between 0 and 100 g per 100g.`)
        return
      }
    }
    if (parsed.protein + parsed.fat + parsed.carbohydrates > 100) {
      setError('Sum of macronutrients cannot exceed 100g per 100g.')
      return
    }

    setSaving(true)
    try {
      const saved = isEdit
        ? await updateIngredient(ingredient.id, parsed)
        : isSuggest
          ? await suggestIngredient(parsed)
          : await createIngredient(parsed)
      onSaved(saved)
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : isSuggest
            ? 'Could not submit suggestion.'
            : 'Could not save ingredient.',
      )
    } finally {
      setSaving(false)
    }
  }

  const title = isEdit ? 'Edit Ingredient' : isSuggest ? 'Suggest Ingredient' : 'Add Ingredient'
  const submitLabel = saving
    ? isSuggest
      ? 'Submitting...'
      : 'Saving...'
    : isEdit
      ? 'Save changes'
      : isSuggest
        ? 'Submit suggestion'
        : 'Add ingredient'

  // Portal avoids nested <form> when opened from inside RecipeFormPage.
  return createPortal(
    <dialog className="modal modal-open" open>
      <div className="modal-box">
        <h3 className="font-bold text-lg">{title}</h3>
        <p className="text-xs text-base-content/60 mt-1">
          Enter macronutrients per 100g.{' '}
          {isSuggest && 'An admin will review your suggestion before it becomes available. '}
          Estimated energy:{' '}
          <span className="font-semibold text-base-content">{previewKcal} kcal</span> / 100g.
        </p>

        <form onSubmit={handleSubmit} className="space-y-3 mt-4">
          {error && (
            <div role="alert" className="alert alert-error alert-soft text-sm">
              <span>{error}</span>
            </div>
          )}

          <fieldset className="fieldset">
            <label className="label" htmlFor="ingredient-name">
              Name
            </label>
            <input
              id="ingredient-name"
              type="text"
              className="input w-full"
              placeholder="e.g. Chicken Breast"
              minLength={2}
              maxLength={100}
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
            />

            <div className="grid grid-cols-3 gap-3 mt-2">
              <div>
                <label className="label" htmlFor="ingredient-protein">
                  Protein (g)
                </label>
                <input
                  id="ingredient-protein"
                  type="number"
                  step="any"
                  min={0}
                  max={100}
                  required
                  className="input w-full"
                  value={protein}
                  onChange={(e) => setProtein(e.target.value)}
                />
              </div>

              <div>
                <label className="label" htmlFor="ingredient-fat">
                  Fat (g)
                </label>
                <input
                  id="ingredient-fat"
                  type="number"
                  step="any"
                  min={0}
                  max={100}
                  required
                  className="input w-full"
                  value={fat}
                  onChange={(e) => setFat(e.target.value)}
                />
              </div>

              <div>
                <label className="label" htmlFor="ingredient-carbs">
                  Carbs (g)
                </label>
                <input
                  id="ingredient-carbs"
                  type="number"
                  step="any"
                  min={0}
                  max={100}
                  required
                  className="input w-full"
                  value={carbohydrates}
                  onChange={(e) => setCarbohydrates(e.target.value)}
                />
              </div>
            </div>
          </fieldset>

          <div className="modal-action">
            <button type="button" className="btn btn-ghost" onClick={onCancel} disabled={saving}>
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving && <span className="loading loading-spinner loading-xs" />}
              {submitLabel}
            </button>
          </div>
        </form>
      </div>
      <form method="dialog" className="modal-backdrop">
        <button type="button" onClick={onCancel} disabled={saving} aria-label="Close">
          close
        </button>
      </form>
    </dialog>,
    document.body,
  )
}
