interface TabRoute {
  key: string;
  name: string;
}
interface TabDescriptor {
  options: { title?: string | undefined; href?: unknown };
}
interface TabPressEvent {
  type: 'tabPress';
  target: string;
  canPreventDefault: true;
}
interface TabPressResult {
  defaultPrevented: boolean;
}

export interface TabBarProps {
  state: { index: number; routes: readonly TabRoute[] };
  descriptors: Record<string, TabDescriptor | undefined>;
  navigation: {
    emit: (event: TabPressEvent) => TabPressResult;
    navigate: (name: string) => void;
  };
}
