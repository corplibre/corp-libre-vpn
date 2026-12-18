import { NativeModule, requireNativeModule } from 'expo';

export type TunnelState = 'disconnected' | 'connecting' | 'connected' | 'failed';

export type Status = {
  managed: boolean;
  slotOwner: 'vpn_app' | 'embedded' | 'external' | 'none';
  state: TunnelState;
  activeTunnel: string | null;
  selectedTunnel: string | null;
  error: string | null;
  needsPermission: boolean;
  alwaysOn: boolean;
  allowSwitch: boolean;
  allowUserDisconnect: boolean;
  allowUserProfiles: boolean;
  tunnels: { name: string; label: string; protocol: string; addedByUser: boolean; server: string | null }[];
  problems: { tunnel: string | null; code: string }[];
  rxBytes: number;
  txBytes: number;
  connectedSince: number;
  address: string | null;
  apps: string[];
  /** 1 connecting, 2 authenticating, 3 opening the session; 0 if the protocol does not tell. */
  stage: number;
  attemptStarted: number;
  failedStage: number;
};

declare class LibreTunnelModule extends NativeModule<{ onChange(status: Status): void }> {
  refresh(): Promise<Status>;
  getStatus(): Promise<Status>;
  connect(name: string): Promise<Status>;
  disconnect(): Promise<Status>;
  requestPermission(): Promise<void>;
  pickProfile(): Promise<void>;
  scanProfile(): Promise<Status>;
  addProfile(name: string, content: string): Promise<Status>;
  removeProfile(name: string): Promise<Status>;
  renameProfile(name: string, label: string): Promise<Status>;
  addSubscriber(server: string, subscriber: string, password: string): Promise<Status>;
}

export default requireNativeModule<LibreTunnelModule>('LibreTunnel');
