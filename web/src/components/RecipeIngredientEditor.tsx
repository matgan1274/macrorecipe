import { useEffect, useRef, useState } from 'react'
import { Plus, Search, Trash2 } from 'lucide-react'
import { searchIngredients } from '../api/recipes'
import type { Ingredient, Macros } from '../api/types'
import { IngredientFormModal } from './IngredientFormModal'
import { MacroBadges } from './MacroBadges'

export interface DraftIngredient {
  ingredientId: string
  name: string
  protein: number
  fat: number
  carbohydrates: number
  amount: string
}

function round1(v: number): number {
  return Math.round(v * 10) / 10
}

function calculatePreviewMacros(items: DraftIngredient[], portions: number): {
  total: Macros
  perPortion: Macros
} {
  let rawP = 0
  let rawF = 0
  let rawC = 0

  for (const item of items) {
    const grams = Number(item.amount)
    if (!Number.isFinite(grams) || grams <= 0) continue
    rawP += (item.protein * grams) / 100
    rawF += (item.fat * grams) / 100
    rawC += (item.carbohydrates * grams) / 100
  }

  const cleanP = Math.round(rawP * 100) / 100
  const cleanF = Math.round(rawF * 100) / 100
  const cleanC = Math.round(rawC * 100) / 100
  const n = portions >= 1 ? portions : 1

  const pPer = cleanP / n
  const fPer = cleanF / n
  const cPer = cleanC / n

  return {
    total: {
      calories: round1(4 * cleanP + 9 * cleanF + 4 * cleanC),
      protein: round1(cleanP),
      fat: round1(cleanF),
      carbohydrates: round1(cleanC),
    },
    perPortion: {
      calories: round1(4 * pPer + 9 * fPer + 4 * cPer),
      protein: round1(pPer),
      fat: round1(fPer),
      carbohydrates: round1(cPer),
    },
  }
}

interface RecipeIngredientEditorProps {
  items: DraftIngredient[]
  portions: number
  onChange: (next: DraftIngredient[]) => void
}

export function RecipeIngredientEditor({
  items,
  portions,
  onChange,
}: RecipeIngredientEditorProps) {
  const [query, setQuery] = useState('')
  const [options, setOptions] = useState<Ingredient[]>([])
  const [menuOpen, setMenuOpen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [suggestOpen, setSuggestOpen] = useState(false)
  const [suggestNotice, setSuggestNotice] = useState<string | null>(null)
  const pickerRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    function handleOutsideClick(e: MouseEvent) {
      if (pickerRef.current && !pickerRef.current.contains(e.target as Node)) {
        setMenuOpen(false)
      }
    }
    document.addEventListener('mousedown', handleOutsideClick)
    return () => document.removeEventListener('mousedown', handleOutsideClick)
  }, [])

  useEffect(() => {
    if (!menuOpen) return
    let active = true
    const id = setTimeout(() => {
      setLoading(true)
      searchIngredients(query, 8)
        .then((res) => {
          if (active) setOptions(res.items)
        })
        .catch(() => {
          if (active) setOptions([])
        })
        .finally(() => {
          if (active) setLoading(false)
        })
    }, 150)

    return () => {
      active = false
      clearTimeout(id)
    }
  }, [query, menuOpen])

  function addIngredient(ing: Ingredient) {
    if (items.some((item) => item.ingredientId === ing.id)) return
    onChange([
      ...items,
      {
        ingredientId: ing.id,
        name: ing.name,
        protein: ing.protein,
        fat: ing.fat,
        carbohydrates: ing.carbohydrates,
        amount: '100',
      },
    ])
    setQuery('')
    setMenuOpen(false)
  }

  function updateAmount(ingredientId: string, amount: string) {
    onChange(
      items.map((item) => (item.ingredientId === ingredientId ? { ...item, amount } : item)),
    )
  }

  function removeItem(ingredientId: string) {
    onChange(items.filter((item) => item.ingredientId !== ingredientId))
  }

  const available = options.filter(
    (opt) => !items.some((item) => item.ingredientId === opt.id),
  )
  const preview = calculatePreviewMacros(items, portions)

  return (
    <section className="card bg-base-100 border border-base-300 shadow-sm">
      <div className="card-body gap-4">
        <div className="flex flex-wrap items-start justify-between gap-2">
          <div>
            <h2 className="card-title text-lg">Ingredients</h2>
            <p className="text-xs text-base-content/60">
              Search ingredients and specify amounts in grams to calculate macros live.
            </p>
          </div>
          <button
            type="button"
            onClick={() => {
              setMenuOpen(false)
              setSuggestNotice(null)
              setSuggestOpen(true)
            }}
            className="btn btn-ghost btn-xs text-primary"
          >
            <Plus className="size-3.5" />
            Suggest ingredient
          </button>
        </div>

        {suggestNotice && (
          <div role="status" className="alert alert-success alert-soft text-sm py-2">
            <span>{suggestNotice}</span>
          </div>
        )}

        <div className="relative" ref={pickerRef}>
          <label className="input w-full">
            <Search className="size-4 text-base-content/50" />
            <input
              type="text"
              placeholder="Search and add ingredient..."
              aria-label="Search and add ingredient"
              value={query}
              onFocus={() => setMenuOpen(true)}
              onChange={(e) => {
                setQuery(e.target.value)
                setMenuOpen(true)
              }}
            />
          </label>

          {menuOpen && (
            <div className="absolute left-0 right-0 top-full mt-1 z-20 bg-base-100 border border-base-300 rounded-box shadow-lg max-h-64 overflow-y-auto">
              {loading ? (
                <div className="p-3 text-center">
                  <span className="loading loading-spinner loading-sm" />
                </div>
              ) : available.length === 0 ? (
                <div className="p-3 flex flex-wrap items-center justify-between gap-2 text-sm text-base-content/60">
                  <span>No matching ingredients.</span>
                  <button
                    type="button"
                    onClick={() => {
                      setMenuOpen(false)
                      setSuggestNotice(null)
                      setSuggestOpen(true)
                    }}
                    className="btn btn-primary btn-xs"
                  >
                    <Plus className="size-3.5" />
                    {query.trim() ? `Suggest "${query.trim()}"` : 'Suggest ingredient'}
                  </button>
                </div>
              ) : (
                <ul className="menu menu-sm p-1">
                  {available.map((ing) => (
                    <li key={ing.id}>
                      <button
                        type="button"
                        onClick={() => addIngredient(ing)}
                        className="flex justify-between"
                      >
                        <span className="inline-flex items-center gap-1.5 font-medium">
                          <Plus className="size-3.5" />
                          {ing.name}
                        </span>
                        <span className="text-xs text-base-content/60">
                          P {ing.protein} · F {ing.fat} · C {ing.carbohydrates} /100g
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </div>

        {items.length === 0 ? (
          <p className="text-sm text-base-content/60">
            No ingredients added yet. Use the search box above to add ingredients.
          </p>
        ) : (
          <div className="overflow-x-auto">
            <table className="table table-sm">
              <thead>
                <tr>
                  <th>Ingredient</th>
                  <th className="w-36">Amount (g)</th>
                  <th className="text-right">Calories</th>
                  <th className="w-10" />
                </tr>
              </thead>
              <tbody>
                {items.map((item) => {
                  const grams = Number(item.amount)
                  const valid = Number.isFinite(grams) && grams > 0
                  const kcal = valid
                    ? Math.round(
                        ((4 * item.protein + 9 * item.fat + 4 * item.carbohydrates) * grams) / 100,
                      )
                    : 0
                  return (
                    <tr key={item.ingredientId}>
                      <td className="font-medium">{item.name}</td>
                      <td>
                        <input
                          type="number"
                          step="any"
                          min="0.1"
                          required
                          aria-label={`${item.name} grams`}
                          className={`input input-sm w-28 ${!valid ? 'input-error' : ''}`}
                          value={item.amount}
                          onChange={(e) => updateAmount(item.ingredientId, e.target.value)}
                        />
                      </td>
                      <td className="text-right text-sm text-base-content/70">{kcal} kcal</td>
                      <td className="text-right">
                        <button
                          type="button"
                          onClick={() => removeItem(item.ingredientId)}
                          className="btn btn-ghost btn-xs text-error"
                          aria-label={`Remove ${item.name}`}
                        >
                          <Trash2 className="size-4" />
                        </button>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t border-base-200">
          <div className="space-y-1">
            <p className="text-xs font-medium text-base-content/70">
              Live Preview · Per Portion
            </p>
            <MacroBadges macros={preview.perPortion} />
          </div>
          <div className="space-y-1">
            <p className="text-xs font-medium text-base-content/70">
              Live Preview · Whole Recipe ({portions >= 1 ? portions : 1}{' '}
              {portions === 1 ? 'portion' : 'portions'})
            </p>
            <MacroBadges macros={preview.total} />
          </div>
        </div>
      </div>

      {suggestOpen && (
        <IngredientFormModal
          key={query.trim()}
          ingredient={null}
          mode="suggest"
          initialName={query.trim()}
          onSaved={(saved) => {
            setSuggestOpen(false)
            setQuery('')
            setSuggestNotice(
              `Suggestion "${saved.name}" submitted. It will be available once approved by an admin.`,
            )
          }}
          onCancel={() => setSuggestOpen(false)}
        />
      )}
    </section>
  )
}
