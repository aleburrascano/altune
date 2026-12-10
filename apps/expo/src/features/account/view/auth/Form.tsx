import type { ComponentProps, ReactElement, ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { AppLink } from '@shared/navigation';
import { Button, Text, spacing, AuthHeroLayout } from '@shared/ui';
import { AuthErrorBanner } from '@features/account/view/auth/ErrorBanner';
import { OAuthButtons } from '@features/account/view/oauth/Buttons';

interface AuthFormProps {
  screenTestID: string;
  tagline: string;
  submitLabel: string;
  onSubmit: () => void;
  pending: boolean;
  canSubmit: boolean;
  state: ComponentProps<typeof AuthErrorBanner>['state'];
  generic: string;
  linkHref: '/sign-in' | '/sign-up';
  linkTestID: string;
  linkQuestion: string;
  linkAction: string;
  children: ReactNode;
}

export function AuthForm({
  screenTestID,
  tagline,
  submitLabel,
  onSubmit,
  pending,
  canSubmit,
  state,
  generic,
  linkHref,
  linkTestID,
  linkQuestion,
  linkAction,
  children,
}: AuthFormProps): ReactElement {
  return (
    <AuthHeroLayout testID={screenTestID} tagline={tagline} background={false}>
      <View style={styles.form}>
        {children}
        <AuthErrorBanner state={state} generic={generic} />
        <Button
          action={linkHref === '/sign-up' ? 'auth.sign_in' : 'auth.sign_up'}
          testID="submit-button"
          label={submitLabel}
          onPress={onSubmit}
          loading={pending}
          disabled={!canSubmit}
        />
        <OAuthButtons />
        <View style={styles.linkWrap}>
          <AppLink href={linkHref} testID={linkTestID}>
            <Text variant="label" tone="secondary">
              {linkQuestion}{' '}
              <Text variant="label" tone="accent">
                {linkAction}
              </Text>
            </Text>
          </AppLink>
        </View>
      </View>
    </AuthHeroLayout>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.sm },
  linkWrap: { alignItems: 'center', paddingTop: spacing.sm },
});
