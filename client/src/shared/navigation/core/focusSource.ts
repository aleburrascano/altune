export type FocusEffect = () => (() => void) | undefined;

export interface FocusSource {
  subscribe: (effect: FocusEffect) => () => void;
}

export interface FocusControl {
  source: FocusSource;
  enter: () => () => void;
}

interface Subscription {
  effect: FocusEffect;
  cleanup: (() => void) | undefined;
}

export function createFocusControl(): FocusControl {
  const subscriptions = new Set<Subscription>();
  let focused = false;

  function start(subscription: Subscription): void {
    subscription.cleanup = subscription.effect();
  }

  function stop(subscription: Subscription): void {
    subscription.cleanup?.();
    subscription.cleanup = undefined;
  }

  function leave(): void {
    focused = false;
    subscriptions.forEach(stop);
  }

  function enter(): () => void {
    focused = true;
    subscriptions.forEach(start);
    return leave;
  }

  function subscribe(effect: FocusEffect): () => void {
    const subscription: Subscription = { effect, cleanup: undefined };
    subscriptions.add(subscription);
    if (focused) start(subscription);
    return () => {
      stop(subscription);
      subscriptions.delete(subscription);
    };
  }

  return { source: { subscribe }, enter };
}
