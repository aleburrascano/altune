import { useRef, useState, type ReactElement } from 'react';

import { ActionSheet, type ActionSheetOption } from '@shared/ui';

import { useSleepOptions } from '@features/playback/view/useSleepTimer';
import { useSpeedOptions } from '@features/playback/view/usePlaybackRate';

type OpenSheet = 'root' | 'speed' | 'sleep' | null;

interface PlayerOptionsSheetsProps {
  open: boolean;
  onClose: () => void;
}

export function PlayerOptionsSheets({ open, onClose }: PlayerOptionsSheetsProps): ReactElement {
  const [sheet, setSheet] = useState<OpenSheet>(null);
  const speed = useSpeedOptions();
  const sleep = useSleepOptions();

  const visible: OpenSheet = sheet ?? (open ? 'root' : null);

  function close(): void {
    setSheet(null);
    onClose();
  }

  const nextSheet = useRef<OpenSheet>(null);
  function closeRoot(): void {
    const next = nextSheet.current;
    nextSheet.current = null;
    if (next !== null) {
      setSheet(next);
      return;
    }
    close();
  }

  const rootOptions: ActionSheetOption[] = [
    {
      label: `Playback speed · ${speed.valueLabel}`,
      testID: 'player-options-speed',
      onPress: () => {
        nextSheet.current = 'speed';
      },
    },
    {
      label: `Sleep timer · ${sleep.valueLabel}`,
      testID: 'player-options-sleep',
      onPress: () => {
        nextSheet.current = 'sleep';
      },
    },
  ];

  return (
    <>
      <ActionSheet
        testID="player-options-sheet"
        visible={visible === 'root'}
        title="Player options"
        options={rootOptions}
        onClose={closeRoot}
      />
      <ActionSheet
        testID="player-speed-sheet"
        visible={visible === 'speed'}
        title="Playback speed"
        options={speed.options}
        onClose={close}
      />
      <ActionSheet
        testID="player-sleep-sheet"
        visible={visible === 'sleep'}
        title="Sleep timer"
        subtitle={sleep.subtitle}
        options={sleep.options}
        onClose={close}
      />
    </>
  );
}
