// Единый список категорий для меню, страницы About и фильтра на главной.
// Значения должны совпадать с полем category во frontmatter постов.
export const CATEGORIES = [
  { name: 'Personal', description: 'Thoughts and experiences from daily life' },
  { name: 'Religion', description: 'Reflections on faith and spirituality' },
  { name: 'Dev', description: 'Software development tutorials and notes' },
] as const

export function isKnownCategory(name: string): boolean {
  return CATEGORIES.some(c => c.name === name)
}
