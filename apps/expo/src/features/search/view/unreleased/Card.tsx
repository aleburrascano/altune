import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Artwork, Tappable, Text, radius, spacing } from '@shared/ui';
import type {
  UnreleasedCard as UnreleasedCardModel,
  UnreleasedCardState,
} from '@features/search/view/unreleased/useTracks';
import type { UnreleasedRowModel } from '@features/search/view/unreleasedRows';
import { RELATED_CARD_WIDTH, sharedStyles } from '@features/search/view/detailStyles';

interface UnreleasedRowProps {
  row: UnreleasedRowModel;
}
interface UnreleasedCardProps {
  row: UnreleasedRowModel;
  card: UnreleasedCardModel;
}
interface VersionsButtonProps {
  row: UnreleasedRowModel;
  onOpen: () => void;
}
interface PressState {
  pressed: boolean;
}

type HintOf = (row: UnreleasedRowModel) => string | null;

function noHint(): null {
  return null;
}

function fixedHint(text: string): HintOf {
  return function hint() {
    return text;
  };
}

function geniusHint(row: UnreleasedRowModel): string | null {
  return row.hasMedia === false ? 'no audio found' : null;
}

function openHint(row: UnreleasedRowModel): string {
  return `Open on ${row.openHost ?? 'link'}`;
}

const CARD_HINTS: Record<UnreleasedCardState, HintOf> = {
  genius: geniusHint,
  open: openHint,
  add: fixedHint('Tap to save'),
  saving: fixedHint('Downloading…'),
  ready: noHint,
  play: fixedHint('Tap to play'),
  failed: fixedHint("Couldn't get it · tap to retry"),
  rejected: fixedHint("Couldn't get it"),
  disabled: noHint,
};

function cardHint(row: UnreleasedRowModel, state: UnreleasedCardState): string | null {
  return CARD_HINTS[state](row);
}

function versionsButtonProps({ row, onOpen }: VersionsButtonProps) {
  return {
    action: 'search.detail.artist.unreleased.versions.open',
    testID: `detail-unreleased-versions-${row.key}`,
    accessibilityRole: 'button' as const,
    accessibilityLabel: `Show ${row.versions.length} versions of ${row.title}`,
    onPress: onOpen,
  };
}

function VersionsButton(props: VersionsButtonProps): ReactElement | null {
  if (!props.row.hasManyVersions) return null;
  return (
    <Tappable {...versionsButtonProps(props)}>
      <Text variant="label" tone="tertiary">{`${props.row.versions.length} versions`}</Text>
    </Tappable>
  );
}

function CardHint({ row, card }: UnreleasedCardProps): ReactElement | null {
  const hint = cardHint(row, card.state);
  if (hint === null) return null;
  return (
    <Text variant="label" tone="tertiary" testID={`detail-unreleased-hint-${row.key}`}>
      {hint}
    </Text>
  );
}

function UnreleasedCover({ row }: UnreleasedRowProps): ReactElement {
  return (
    <Artwork
      uri={row.coverUrl}
      size={RELATED_CARD_WIDTH}
      radius={radius.md}
      accessibilityLabel={row.title}
    />
  );
}

function QualityLine({ row }: UnreleasedRowProps): ReactElement | null {
  if (row.quality === null) return null;
  return (
    <Text variant="label" tone="secondary" testID={`detail-unreleased-quality-${row.key}`}>
      {row.quality}
    </Text>
  );
}

function UnreleasedTitle({ row, card }: UnreleasedCardProps): ReactElement {
  return (
    <View style={styles.title}>
      <Text variant="body" numberOfLines={1}>
        {row.title}
      </Text>
      <QualityLine row={row} />
      <CardHint row={row} card={card} />
    </View>
  );
}

function pressedCardStyle({ pressed }: PressState) {
  return [styles.card, pressed ? sharedStyles.pressed : null];
}

type LabelOf = (row: UnreleasedRowModel) => string;

function saveLabel(row: UnreleasedRowModel): string {
  return `Save ${row.title}`;
}

function geniusLabel(row: UnreleasedRowModel): string {
  return `Open ${row.title} on Genius`;
}

function openLabel(row: UnreleasedRowModel): string {
  return `Open ${row.title} on ${row.openHost ?? 'link'}`;
}

function playLabel(row: UnreleasedRowModel): string {
  return `Play ${row.title}`;
}

const CARD_LABELS: Record<UnreleasedCardState, LabelOf> = {
  genius: geniusLabel,
  open: openLabel,
  play: playLabel,
  add: saveLabel,
  saving: saveLabel,
  ready: saveLabel,
  failed: saveLabel,
  rejected: saveLabel,
  disabled: saveLabel,
};

function cardLabel(row: UnreleasedRowModel, state: UnreleasedCardState): string {
  return CARD_LABELS[state](row);
}

const LINK_STATES: ReadonlySet<UnreleasedCardState> = new Set(['genius', 'open']);

function unreleasedRowProps({ row, card }: UnreleasedCardProps) {
  return {
    action: `search.detail.artist.unreleased.${card.state}`,
    testID: `detail-unreleased-${row.key}`,
    onPress: card.onPress,
    accessibilityRole: LINK_STATES.has(card.state) ? ('link' as const) : ('button' as const),
    accessibilityLabel: cardLabel(row, card.state),
    style: pressedCardStyle,
  };
}

interface VersionsAccess {
  onOpen: () => void;
  onLongPress: (() => void) | undefined;
}
type UnreleasedCardViewProps = UnreleasedCardProps & {
  versions: VersionsAccess;
};

function CardPress({ row, card, versions }: UnreleasedCardViewProps): ReactElement {
  return (
    <Tappable {...unreleasedRowProps({ row, card })} onLongPress={versions.onLongPress}>
      <UnreleasedCover row={row} />
      <UnreleasedTitle row={row} card={card} />
    </Tappable>
  );
}

export function UnreleasedCard(props: UnreleasedCardViewProps): ReactElement {
  return (
    <View style={styles.column}>
      <CardPress {...props} />
      <VersionsButton row={props.row} onOpen={props.versions.onOpen} />
    </View>
  );
}

const styles = StyleSheet.create({
  column: { width: RELATED_CARD_WIDTH, gap: spacing.xs },
  card: { width: RELATED_CARD_WIDTH, gap: spacing.xs },
  title: { marginTop: spacing.xs },
});
