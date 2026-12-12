import { useJourneyAction } from '@shared/actions/view/journeyAction';
import { usePerformAction } from '@shared/actions/view/usePerformAction';
import type {
  ActionName,
  BuiltEvent,
  ClientEventType,
  Journey,
  JourneyEnv,
} from '@shared/telemetry';
import type { ComponentProps } from 'react';
import { Link, NavLink } from 'react-router-dom';

type LinkProps = Omit<ComponentProps<typeof Link>, 'onClick'>;
type NavLinkProps = Omit<ComponentProps<typeof NavLink>, 'onClick'>;

interface Begun<Start extends ClientEventType> {
  readonly journey: Journey<Start>;
  readonly event: BuiltEvent;
}

interface JourneyStarter<Start extends ClientEventType> {
  readonly begin: (env: JourneyEnv) => Begun<Start>;
  readonly onJourney: (journey: Journey<Start>) => void;
}

interface ActionLinkProps extends LinkProps {
  readonly action: ActionName;
  readonly onGuardedAct?: () => void;
}

interface ActionNavLinkProps<Start extends ClientEventType> extends NavLinkProps {
  readonly action: ActionName;
  readonly journey?: JourneyStarter<Start>;
}

export function ActionLink({ action, onGuardedAct, ...native }: ActionLinkProps) {
  const perform = usePerformAction();
  return (
    <Link
      {...native}
      onClick={() => {
        if (onGuardedAct === undefined) perform(action);
        else onGuardedAct();
      }}
    />
  );
}

export function ActionNavLink<Start extends ClientEventType>({
  action,
  journey,
  ...native
}: ActionNavLinkProps<Start>) {
  const perform = usePerformAction();
  const startJourney = useJourneyAction();
  return (
    <NavLink
      {...native}
      onClick={() => {
        if (journey === undefined) perform(action);
        else journey.onJourney(startJourney(action, journey.begin));
      }}
    />
  );
}
