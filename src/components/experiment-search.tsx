import { SearchIcon } from "lucide-react"
import { useEffect, useRef, useState } from "react"
import { Link, useNavigate } from "react-router"
import { Input } from "@/components/ui/input"
import { experimentItems } from "@/experiments"

export function ExperimentSearch() {
  const navigate = useNavigate()
  const [query, setQuery] = useState("")
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(-1)
  const resultsRef = useRef<HTMLDivElement>(null)
  const term = query.trim().toLocaleLowerCase()
  const results = term ? experimentItems.filter((item) => item.title.toLocaleLowerCase().includes(term)) : []
  const showResults = open && term.length > 0

  useEffect(() => {
    resultsRef.current?.children[activeIndex]?.scrollIntoView({ block: "nearest" })
  }, [activeIndex])

  function closeSearch() {
    setOpen(false)
    setActiveIndex(-1)
  }

  return (
    <search
      className="relative ml-auto min-w-0 flex-1 sm:max-w-sm"
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) closeSearch()
      }}
    >
      <SearchIcon
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        type="search"
        role="combobox"
        aria-label="搜索实验名称"
        aria-autocomplete="list"
        aria-expanded={showResults}
        aria-controls={showResults ? "experiment-search-results" : undefined}
        aria-activedescendant={
          showResults && activeIndex >= 0 ? `experiment-search-result-${activeIndex}` : undefined
        }
        placeholder="搜索实验名称…"
        autoComplete="off"
        className="h-9 pl-9"
        value={query}
        onFocus={() => setOpen(true)}
        onChange={(event) => {
          setQuery(event.target.value)
          setActiveIndex(-1)
          setOpen(true)
        }}
        onKeyDown={(event) => {
          if (event.nativeEvent.isComposing) return
          if (event.key === "Escape") {
            event.preventDefault()
            closeSearch()
          } else if ((event.key === "ArrowDown" || event.key === "ArrowUp") && results.length > 0) {
            event.preventDefault()
            setOpen(true)
            setActiveIndex((current) =>
              event.key === "ArrowDown"
                ? (current + 1) % results.length
                : current <= 0
                  ? results.length - 1
                  : current - 1,
            )
          } else if (event.key === "Enter" && showResults && results.length > 0) {
            event.preventDefault()
            navigate(`/experiments/${results[Math.max(0, activeIndex)].id}`)
            setQuery("")
            closeSearch()
          }
        }}
      />
      {showResults && (
        <div className="absolute inset-x-0 top-full mt-2 overflow-hidden rounded-lg border bg-popover text-popover-foreground shadow-md">
          <p role="status" className="px-3 py-2 text-xs text-muted-foreground">
            {results.length ? `找到 ${results.length} 个实验` : "未找到匹配的实验，请尝试其他名称。"}
          </p>
          <div
            id="experiment-search-results"
            role="listbox"
            aria-label="实验搜索结果"
            ref={resultsRef}
            className="max-h-72 overflow-y-auto overscroll-contain p-1"
          >
            {results.map((item, index) => (
              <Link
                key={item.id}
                id={`experiment-search-result-${index}`}
                role="option"
                aria-selected={activeIndex === index}
                tabIndex={-1}
                to={`/experiments/${item.id}`}
                className={`block rounded-md px-3 py-2 text-sm break-words hover:bg-accent ${activeIndex === index ? "bg-accent" : ""}`}
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => {
                  setQuery("")
                  closeSearch()
                }}
              >
                {item.title}
              </Link>
            ))}
          </div>
        </div>
      )}
    </search>
  )
}
