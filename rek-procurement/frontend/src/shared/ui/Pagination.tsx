interface PaginationProps {
  total: number
  limit: number
  offset: number
  onPage: (offset: number) => void
}

export function Pagination({ total, limit, offset, onPage }: PaginationProps) {
  const page = Math.floor(offset / limit) + 1
  const totalPages = Math.max(1, Math.ceil(total / limit))
  const canPrev = offset > 0
  const canNext = offset + limit < total

  return (
    <nav className="flex items-center justify-between border-t border-slate-200 px-4 py-3" aria-label="Пагинация">
      <p className="text-sm text-slate-600">
        Показано {offset + 1}–{Math.min(offset + limit, total)} из {total}
      </p>
      <div className="flex gap-2">
        <button
          type="button"
          onClick={() => onPage(Math.max(0, offset - limit))}
          disabled={!canPrev}
          className="rounded-lg border border-slate-300 px-3 py-1 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 disabled:pointer-events-none focus:outline-none focus:ring-2 focus:ring-accent"
          aria-label="Предыдущая страница"
        >
          Назад
        </button>
        <span className="flex items-center px-3 text-sm text-slate-600" aria-current="page">
          {page} / {totalPages}
        </span>
        <button
          type="button"
          onClick={() => onPage(offset + limit)}
          disabled={!canNext}
          className="rounded-lg border border-slate-300 px-3 py-1 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 disabled:pointer-events-none focus:outline-none focus:ring-2 focus:ring-accent"
          aria-label="Следующая страница"
        >
          Вперёд
        </button>
      </div>
    </nav>
  )
}
