import { createAppStateHub, type AppLifecycleState } from '@shared/lifecycle';
import { createAppStateDriver } from '@testing/fakes/lifecycle/inMemoryAppStateSource';

function hubOver(initial?: AppLifecycleState) {
  const app = createAppStateDriver(initial);
  return { app, hub: createAppStateHub(app.source) };
}

describe('createAppStateHub', () => {
  it('calls the listener on each app state change', () => {
    const { app, hub } = hubOver();
    const listener = jest.fn();
    hub.subscribe(listener);

    app.change('background');
    app.change('active');

    expect(listener.mock.calls).toEqual([['background'], ['active']]);
  });

  it('stops calling the listener once unsubscribed', () => {
    const { app, hub } = hubOver();
    const listener = jest.fn();
    const unsubscribe = hub.subscribe(listener);

    unsubscribe();
    app.change('background');

    expect(listener).not.toHaveBeenCalled();
  });

  it('keeps calling the other listeners when one unsubscribes', () => {
    const { app, hub } = hubOver();
    const leaving = jest.fn();
    const staying = jest.fn();
    const unsubscribe = hub.subscribe(leaving);
    hub.subscribe(staying);

    unsubscribe();
    app.change('inactive');

    expect(leaving).not.toHaveBeenCalled();
    expect(staying).toHaveBeenCalledWith('inactive');
  });

  it('lets the driver count who is listening, one fewer after an unsubscribe', () => {
    const { app, hub } = hubOver();
    const unsubscribe = hub.subscribe(jest.fn());
    hub.subscribe(jest.fn());
    const listening = app.listenerCount();

    unsubscribe();

    expect(app.listenerCount()).toBe(listening - 1);
  });

  it('reports whether the app is active from the current state', () => {
    const { app, hub } = hubOver('active');
    expect(hub.isActive()).toBe(true);

    app.change('background');

    expect(hub.isActive()).toBe(false);
  });

  it('starts from the state the source was given', () => {
    const { hub } = hubOver('background');
    expect(hub.isActive()).toBe(false);
  });

  it('keeps two hubs apart, each hearing only its own source', () => {
    const first = hubOver();
    const second = hubOver();
    const heard = jest.fn();
    second.hub.subscribe(heard);

    first.app.change('background');

    expect(heard).not.toHaveBeenCalled();
  });

  it('hands every change of a source the app sets to each listener', () => {
    const published: AppLifecycleState[] = [];
    const publishers: ((state: AppLifecycleState) => void)[] = [];
    const hub = createAppStateHub({
      current: () => 'unknown',
      onChange: (publish) => {
        publishers.push(publish);
        return () => undefined;
      },
    });

    hub.subscribe((state) => published.push(state));
    for (const publish of publishers) publish('extension');

    expect(published).toEqual(['extension']);
    expect(hub.isActive()).toBe(false);
  });
});
