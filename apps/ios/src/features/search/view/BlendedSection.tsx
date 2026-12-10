import type { ReactElement, ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';
import { ChevronRight } from 'lucide-react-native';

import {
  Text,
  PRESSED_STYLE,
  spacing,
  useTheme,
  useWideWebLayout,
  Tappable,
  touchTarget,
} from '@shared/ui';
import { DiscoverRow } from '@features/search/view/DiscoverRow';
import { ResultsList, type ResultsCommonProps } from '@features/search/view/ResultsList';
import { SectionLabel } from '@features/search/view/SectionLabel';
import { SectionGrid, useGridColumns } from '@features/search/view/SectionGrid';
import { TopResultCard } from '@features/search/view/TopResultCard';
import { kindLabel } from '@features/search/core/resultDisplay';
import type { ResultRowModel } from '@features/search/core/resultRow';
import type { ResultSectionModel } from '@features/search/core/discoverResults';
import type { DiscoveryKind } from '@shared/catalog';

interface SeeAllLinkProps {
  kind: DiscoveryKind;
  title: string;
  onSeeAll: (kind: DiscoveryKind) => void;
}

interface PressState {
  pressed: boolean;
}

function seeAllPressableProps({ kind, title, onSeeAll }: SeeAllLinkProps) {
  return {
    testID: `discover-see-all-${kind}`,
    onPress: () => onSeeAll(kind),
    accessibilityRole: 'button' as const,
    accessibilityLabel: `See all ${title.toLowerCase()}`,
    hitSlop: 8,
    style: ({ pressed }: PressState) => [seeAllStyles.seeAll, pressed ? PRESSED_STYLE : null],
  };
}

function SeeAllChevron(): ReactElement {
  const theme = useTheme();
  return <ChevronRight size={16} color={theme.color.accent} />;
}

interface SeeAllLabelProps {
  title: string;
}

function SeeAllLabel({ title }: SeeAllLabelProps): ReactElement {
  return (
    <>
      <Text variant="label" tone="accent">
        See all {title.toLowerCase()}
      </Text>
      <SeeAllChevron />
    </>
  );
}

function SeeAllLink(props: SeeAllLinkProps): ReactElement {
  return (
    <Tappable action="search.section.see_all" {...seeAllPressableProps(props)}>
      <SeeAllLabel title={props.title} />
    </Tappable>
  );
}

const seeAllStyles = StyleSheet.create({
  seeAll: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.xs,
    paddingVertical: spacing.md,
    alignSelf: 'flex-start',
    minHeight: touchTarget,
  },
});

function isGridKind(kind: DiscoveryKind): boolean {
  return kind === 'album' || kind === 'artist';
}

const SECTION_ITEM_CAP = 20;

interface SectionRowsProps {
  items: readonly ResultRowModel[];
}

function SectionRows({ items }: SectionRowsProps): ReactElement {
  return (
    <>
      {items.map((item, i) => (
        <DiscoverRow key={item.key} picked={item} position={i} />
      ))}
    </>
  );
}

interface SectionActions {
  columns: number;
  onSeeAll: (kind: DiscoveryKind) => void;
}

interface SectionBlockProps {
  section: ResultSectionModel;
  asGrid: boolean;
  actions: SectionActions;
}

interface SectionItemsProps {
  asGrid: boolean;
  renderedItems: readonly ResultRowModel[];
  actions: SectionActions;
}

function SectionItemsView({ asGrid, renderedItems, actions }: SectionItemsProps): ReactElement {
  return asGrid ? (
    <SectionGrid items={renderedItems} columns={actions.columns} />
  ) : (
    <SectionRows items={renderedItems} />
  );
}

function sectionBlockFacts(section: ResultSectionModel) {
  const title = kindLabel(section.kind, { plural: true });
  const renderedItems = section.items.slice(0, SECTION_ITEM_CAP);
  const hasMoreThanRendered = section.hasMore || section.items.length > renderedItems.length;
  return { title, renderedItems, hasMoreThanRendered };
}

function SectionBlock({ section, asGrid, actions }: SectionBlockProps): ReactElement {
  const { title, renderedItems, hasMoreThanRendered } = sectionBlockFacts(section);
  return (
    <View style={styles.section}>
      <SectionLabel style={styles.sectionHeaderSpacing}>{title.toUpperCase()}</SectionLabel>
      <SectionItemsView asGrid={asGrid} renderedItems={renderedItems} actions={actions} />
      {hasMoreThanRendered ? (
        <SeeAllLink kind={section.kind} title={title} onSeeAll={actions.onSeeAll} />
      ) : null}
    </View>
  );
}

interface BlendedSectionProps {
  sections: readonly ResultSectionModel[];
  topResult: ResultRowModel | undefined;
  onSeeAll: (filter: DiscoveryKind) => void;
  common: ResultsCommonProps;
  footerExtra?: ReactNode;
}

function blendedHeaderExtra(topResult: ResultRowModel | undefined) {
  return topResult !== undefined ? <TopResultCard picked={topResult} /> : null;
}

interface BlendedRenderContext {
  isWide: boolean;
  actions: SectionActions;
}

interface BlendedSectionItemProps {
  section: ResultSectionModel;
  ctx: BlendedRenderContext;
}

function BlendedSectionItem({ section, ctx }: BlendedSectionItemProps): ReactElement {
  const asGrid = ctx.isWide && isGridKind(section.kind);
  return <SectionBlock section={section} asGrid={asGrid} actions={ctx.actions} />;
}

interface BlendedListItem {
  item: ResultSectionModel;
}

function blendedSectionRenderItem(ctx: BlendedRenderContext) {
  function renderBlendedItem({ item: section }: BlendedListItem): ReactElement {
    return <BlendedSectionItem section={section} ctx={ctx} />;
  }
  return renderBlendedItem;
}

function visibleSections(sections: readonly ResultSectionModel[]): ResultSectionModel[] {
  return sections.filter((section) => section.items.length > 0);
}

function useBlendedRenderContext(onSeeAll: (kind: DiscoveryKind) => void) {
  const isWide = useWideWebLayout();
  const [columns, onLayout] = useGridColumns();
  const actions = { columns, onSeeAll };
  return { ctx: { isWide, actions }, columns, onLayout };
}

interface ResultsListArgs {
  props: BlendedSectionProps;
  ctx: BlendedRenderContext;
  visible: readonly ResultSectionModel[];
}

function blendedResultsListProps({ props, ctx, visible }: ResultsListArgs) {
  const { topResult, common } = props;
  return {
    keyExtractor: (section: ResultSectionModel) => section.kind,
    pairFirstItemWithHeader: visible[0]?.kind === 'track',
    headerExtra: blendedHeaderExtra(topResult),
    common,
    footerExtra: props.footerExtra,
    renderItem: blendedSectionRenderItem(ctx),
  };
}

export function BlendedSection(props: BlendedSectionProps): ReactElement {
  const { ctx, onLayout } = useBlendedRenderContext(props.onSeeAll);
  const visible = visibleSections(props.sections);
  const rest = blendedResultsListProps({ props, ctx, visible });
  return (
    <View style={styles.measure} onLayout={onLayout} testID="discover-blended-section">
      <ResultsList data={visible} {...rest} />
    </View>
  );
}

const styles = StyleSheet.create({
  measure: { flex: 1 },
  sectionHeaderSpacing: { marginBottom: spacing.sm, marginTop: spacing.sm },
  section: { marginBottom: spacing.xl },
});
