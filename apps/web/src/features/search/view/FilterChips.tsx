import { strings } from '@generated/strings';
import { RESULT_FILTERS } from '@features/search/core/resultsFilter';
import type { ResultsFilter } from '@features/search/core/resultsFilter';

interface FilterChipsProps {
  value: ResultsFilter;
  onChange: (filter: ResultsFilter) => void;
}

export function FilterChips({ value, onChange }: FilterChipsProps) {
  return (
    <ul className="chip-row" aria-label={strings.search.filters.label}>
      {RESULT_FILTERS.map((chip) => (
        <li key={chip.value}>
          <button
            type="button"
            className="chip"
            aria-pressed={chip.value === value}
            onClick={() => {
              onChange(chip.value);
            }}
          >
            {chip.label}
          </button>
        </li>
      ))}
    </ul>
  );
}
