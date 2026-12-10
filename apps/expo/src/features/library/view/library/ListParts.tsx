import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import { Text, spacing, Tappable } from '@shared/ui';
import type { ListPaging, SortKey } from '@features/library/core/library/view';

export interface ActiveView {
  content: ReactElement;
  count: number;
  noun: string;
  options: readonly { key: SortKey; label: string }[];
  isLoading: boolean;
  error: Error | null;
  onRetry: () => void;
}

interface LibraryEmptyMessageProps {
  label: string;
}

export function LibraryEmptyMessage({ label }: LibraryEmptyMessageProps): ReactElement {
  return (
    <View style={styles.empty}>
      <Text variant="body" tone="secondary">
        {label}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  empty: { flex: 1, alignItems: 'center', paddingTop: spacing['3xl'] },
});

interface ListLoadingMoreFooterProps {
  loading: boolean;
  failed: boolean;
  onRetry: (() => void) | undefined;
}

const RETRY_LABEL = "Couldn't load more. Tap to retry";

interface FooterTextProps {
  children: string;
}

function FooterText({ children }: FooterTextProps): ReactElement {
  return (
    <Text variant="caption" tone="tertiary">
      {children}
    </Text>
  );
}

const RETRY_ACCESSIBILITY = {
  testID: 'library-load-more-retry',
  accessibilityRole: 'button',
  accessibilityLabel: RETRY_LABEL,
} as const;

interface RetryFooterProps {
  onRetry: (() => void) | undefined;
}

function RetryFooter({ onRetry }: RetryFooterProps): ReactElement {
  return (
    <Tappable
      action="library.load_more.retry"
      {...RETRY_ACCESSIBILITY}
      style={footerStyles.footer}
      onPress={() => onRetry?.()}
    >
      <FooterText>{RETRY_LABEL}</FooterText>
    </Tappable>
  );
}

function LoadingFooter(): ReactElement {
  return (
    <View style={footerStyles.footer}>
      <FooterText>Loading more…</FooterText>
    </View>
  );
}

function ListLoadingMoreFooter({
  loading,
  failed,
  onRetry,
}: ListLoadingMoreFooterProps): ReactElement | null {
  if (failed && !loading) return <RetryFooter onRetry={onRetry} />;
  return loading ? <LoadingFooter /> : null;
}

interface ListPagingFooterProps {
  paging: ListPaging | undefined;
}

export function ListPagingFooter({ paging }: ListPagingFooterProps): ReactElement | null {
  return (
    <ListLoadingMoreFooter
      loading={paging?.isFetchingNextPage === true}
      failed={paging?.nextPageFailed === true}
      onRetry={paging?.onRetryNextPage}
    />
  );
}

const footerStyles = StyleSheet.create({
  footer: { alignItems: 'center', paddingVertical: spacing.lg },
});
