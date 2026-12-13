import type { ResultsFilter } from '@features/search/core/resultsFilter';
import { RESULT_FILTERS } from '@features/search/core/resultsFilter';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

interface FilterChipsProps {
  value: ResultsFilter;
  onChange: (filter: ResultsFilter) => void;
}

export function FilterChips({ value, onChange }: FilterChipsProps) {
  return (
    <div className="sx-chips">
      <fieldset className="segments" aria-label={strings.search.filters.label}>
        {RESULT_FILTERS.map((chip) => (
          <ActionButton
            key={chip.value}
            action="discover.filter.select"
            aria-pressed={chip.value === value}
            onAct={() => {
              onChange(chip.value);
            }}
          >
            {chip.label}
          </ActionButton>
        ))}
      </fieldset>
    </div>
  );
}
