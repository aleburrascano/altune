import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { ModalFrame, Text, spacing, useTheme, sheetGrabber, sheetTopRadius } from '@shared/ui';
import type {
  UnreleasedRowModel,
  UnreleasedVersionModel,
} from '@features/search/view/unreleasedRows';

interface UnreleasedVersionsSheetProps {
  row: UnreleasedRowModel;
  visible: boolean;
  onClose: () => void;
}

const CLOSE_ACTION = 'search.detail.artist.unreleased.versions.close';

interface RowProps {
  row: UnreleasedRowModel;
}
interface QualityProps {
  quality: string | null;
}
interface VersionRowProps {
  version: UnreleasedVersionModel;
  testID: string;
}

function QualityText({ quality }: QualityProps): ReactElement | null {
  if (quality === null) return null;
  return (
    <Text variant="label" tone="secondary">
      {quality}
    </Text>
  );
}

function VersionRow({ version, testID }: VersionRowProps): ReactElement {
  return (
    <View style={sheetStyles.row} testID={testID}>
      <Text variant="body">{version.label ?? version.title}</Text>
      <QualityText quality={version.quality} />
    </View>
  );
}

function VersionRows({ row }: RowProps): ReactElement {
  const rows = row.versions.map((version, index) => (
    <VersionRow
      key={`${index}-${version.title}`}
      version={version}
      testID={`detail-unreleased-version-${row.key}-${index}`}
    />
  ));
  return <>{rows}</>;
}

function SheetTitle({ row }: RowProps): ReactElement {
  return (
    <Text variant="title" numberOfLines={2} style={sheetStyles.title}>
      {row.title}
    </Text>
  );
}

function SheetBody({ row }: RowProps): ReactElement {
  const { color } = useTheme();
  return (
    <View style={[sheetStyles.sheet, { backgroundColor: color.surface1 }]}>
      <View style={[sheetStyles.handle, { backgroundColor: color.border }]} />
      <SheetTitle row={row} />
      <VersionRows row={row} />
    </View>
  );
}

function frameProps({ row, visible, onClose }: UnreleasedVersionsSheetProps) {
  const testID = `detail-unreleased-versions-sheet-${row.key}`;
  return { visible, onClose, testID, variant: 'sheet' as const, closeAction: CLOSE_ACTION };
}

export function UnreleasedVersionsSheet(props: UnreleasedVersionsSheetProps): ReactElement {
  return (
    <ModalFrame {...frameProps(props)}>
      <SheetBody row={props.row} />
    </ModalFrame>
  );
}

const sheetStyles = StyleSheet.create({
  sheet: {
    borderTopLeftRadius: sheetTopRadius,
    borderTopRightRadius: sheetTopRadius,
    paddingHorizontal: spacing.xl,
    paddingBottom: spacing['3xl'],
    paddingTop: spacing.md,
  },
  handle: { ...sheetGrabber, alignSelf: 'center', marginBottom: spacing.lg },
  title: { marginBottom: spacing.md },
  row: { paddingVertical: spacing.md, gap: spacing.xs },
});
