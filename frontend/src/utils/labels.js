export const OPERATIONS = [
  { value: 'addition', label: 'Сложение' },
  { value: 'subtraction', label: 'Вычитание' },
  { value: 'scalar_product', label: 'Скалярное произведение' },
  { value: 'cross_product', label: 'Векторное произведение' },
  { value: 'angle', label: 'Угол между векторами' },
  { value: 'mixed_product', label: 'Смешанное произведение' },
  { value: 'coplanarity', label: 'Компланарность' },
]

export const DIFFICULTIES = [
  { value: 'easy', label: 'Лёгкая' },
  { value: 'medium', label: 'Средняя' },
  { value: 'hard', label: 'Сложная' },
]

export function operationLabel(op) {
  return OPERATIONS.find((o) => o.value === op)?.label || op
}

export function difficultyLabel(d) {
  return DIFFICULTIES.find((x) => x.value === d)?.label || d
}

export function difficultyClass(d) {
  return ['easy', 'medium', 'hard'].includes(d) ? `difficulty-${d}` : ''
}

export function formatDuration(seconds) {
  const total = Math.max(0, Number(seconds) || 0)
  const minutes = Math.floor(total / 60)
  const rest = total % 60
  if (minutes === 0) return `${rest} сек.`
  if (rest === 0) return `${minutes} мин.`
  return `${minutes} мин. ${rest} сек.`
}

export function formatPercent(value) {
  return `${(Number(value) || 0).toFixed(0)}%`
}

export function roleLabel(role) {
  const map = { admin: 'Администратор', teacher: 'Преподаватель', student: 'Студент' }
  return map[role] || role
}

export function isScalarOperation(op) {
  return ['scalar_product', 'angle', 'mixed_product', 'coplanarity'].includes(op)
}

export function formatAnswer(ans) {
  if (ans == null) return '—'
  if (typeof ans === 'number') return Number(ans.toFixed(4))
  if (typeof ans === 'object' && 'x' in ans) {
    return `(${ans.x}, ${ans.y}, ${ans.z})`
  }
  return String(ans)
}
