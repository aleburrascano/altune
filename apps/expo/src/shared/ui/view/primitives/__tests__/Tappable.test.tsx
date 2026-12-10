import { Text } from 'react-native';
import { asTrackId } from '@shared/catalog';
import { fireEvent, render, screen } from '@testing-library/react-native';

import { createAppTelemetry, type ClientEvent, type Telemetry } from '@shared/telemetry';
import { memoryOutboxStore } from '@testing/fakes/telemetry/memoryOutbox';
import { testAppState, testDevice, testLifecycle, TestServices } from '@testing/test/services';
import { Tappable } from '@shared/ui';
import type { ReactElement } from 'react';

let sent: ClientEvent[];
let order: string[];
let telemetry: Telemetry;

function recordSent(event: ClientEvent): Promise<void> {
  sent.push(event);
  order.push('record');
  return Promise.resolve();
}

function renderWithTelemetry(ui: ReactElement) {
  return render(<TestServices telemetry={telemetry}>{ui}</TestServices>);
}

beforeEach(() => {
  sent = [];
  order = [];
  telemetry = createAppTelemetry({
    store: memoryOutboxStore(),
    send: recordSent,
    session: testLifecycle,
    appState: testAppState,
    appVersion: testDevice.appVersion,
  });
});

afterEach(() => {
  telemetry.dispose();
});

describe('Tappable', () => {
  it('records one tapped action with the track id, then calls onPress', () => {
    const onPress = jest.fn(() => order.push('press'));
    renderWithTelemetry(
      <Tappable action="a.b" trackId={asTrackId('t1')} onPress={onPress} testID="t">
        <Text>x</Text>
      </Tappable>,
    );
    fireEvent.press(screen.getByTestId('t'));
    expect(sent).toHaveLength(1);
    expect(sent[0]).toMatchObject({
      type: 'user_action',
      payload: { action: 'a.b', outcome: 'tapped', track_id: 't1' },
    });
    expect(order).toEqual(['record', 'press']);
  });

  it('passes the press event to onPress', () => {
    const onPress = jest.fn();
    renderWithTelemetry(
      <Tappable action="a.b" onPress={onPress} testID="t">
        <Text>x</Text>
      </Tappable>,
    );
    const event = { stopPropagation: jest.fn() };
    fireEvent.press(screen.getByTestId('t'), event);
    expect(onPress).toHaveBeenCalledWith(expect.objectContaining(event));
  });

  it('records nothing and does not press when disabled', () => {
    const onPress = jest.fn();
    renderWithTelemetry(
      <Tappable action="a.b" onPress={onPress} disabled testID="t">
        <Text>x</Text>
      </Tappable>,
    );
    fireEvent.press(screen.getByTestId('t'));
    expect(sent).toEqual([]);
    expect(onPress).not.toHaveBeenCalled();
  });

  it('still presses with no telemetry provider above it, recording nothing', () => {
    const onPress = jest.fn();
    render(
      <Tappable action="a.b" onPress={onPress} testID="t">
        <Text>x</Text>
      </Tappable>,
    );
    fireEvent.press(screen.getByTestId('t'));
    expect(onPress).toHaveBeenCalledTimes(1);
    expect(sent).toEqual([]);
  });
});
