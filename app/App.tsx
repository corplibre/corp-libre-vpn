import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useState } from 'react';
import {
  type GestureResponderEvent,
  AppState,
  Linking,
  Modal,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';

import { AddSubscriber } from './AddSubscriber';
import { AddTunnel } from './AddTunnel';
import { Button } from './Button';
import { Hero } from './Hero';
import LibreTunnel, { type Status } from './modules/libre-tunnel';
import { Menu, type Anchor, type MenuItem } from './Menu';
import { Progress } from './Progress';
import { messages as m, describe, explain } from './messages';
import { colors } from './theme';
import { Traffic } from './Traffic';

const PROJECT_URL = 'https://www.re-x.info/projects/libre-corp/';

type Tunnel = Status['tunnels'][number];

// A subscriber file is named after its number; that is not a name to show a person.
const title = (tunnel: Tunnel) => {
  const file = tunnel.protocol === 'n3iwf' && /^n3iwf(?:[-_ ]?(\d+))?(?:[-_ ][a-z]+)?$/i.exec(tunnel.label);
  return file ? m.defaultName(file[1] ?? '') : tunnel.label;
};

const subtitle = (tunnel: Tunnel) =>
  [m.kind[tunnel.protocol] ?? tunnel.protocol, tunnel.server].filter(Boolean).join(' · ');

type Measurable = { measureInWindow(done: (x: number, y: number, width: number, height: number) => void): void };

/**
 * The state and the connections; only what is needed at the moment. Where policy allows it (always
 * on an unmanaged device), the menu in the top right adds one from a file or by typing it in.
 */
export default function App() {
  const [status, setStatus] = useState<Status | null>(null);

  const [adding, setAdding] = useState(false);
  const [signingIn, setSigningIn] = useState(false);
  const [menu, setMenu] = useState<MenuItem[] | null>(null);
  const [anchor, setAnchor] = useState<Anchor | null>(null);
  // A menu opens from whatever was pressed.
  const openMenu = (event: GestureResponderEvent, items: MenuItem[]) =>
    (event.currentTarget as unknown as Measurable).measureInWindow((x, y, width, height) => {
      setAnchor({ x, y, width, height });
      setMenu(items);
    });
  const [renaming, setRenaming] = useState<{ name: string; label: string } | null>(null);
  // Work the app itself is waiting for, and whether the person put the connecting window away.
  const [working, setWorking] = useState<string | null>(null);
  const [hidden, setHidden] = useState(false);
  const connecting = status?.state === 'connecting';
  useEffect(() => {
    if (!connecting) setHidden(false);
  }, [connecting]);

  const refresh = useCallback(() => {
    LibreTunnel.refresh().then(setStatus);
  }, []);

  useEffect(() => {
    const changes = LibreTunnel.addListener('onChange', setStatus);
    // Also catches the return from the VPN consent dialog.
    const foreground = AppState.addEventListener('change', (s) => s === 'active' && refresh());
    const poll = setInterval(() => LibreTunnel.getStatus().then(setStatus), 1000);
    refresh();
    return () => {
      changes.remove();
      foreground.remove();
      clearInterval(poll);
    };
  }, [refresh]);

  if (!status) return <View style={styles.screen} />;

  const owner = status.slotOwner === 'vpn_app';
  const connected = status.state === 'connected';
  const busy = status.state === 'connecting';
  // The card shows one connection: the running one, else the one policy or the user has picked.
  const main =
    status.tunnels.find((t) => t.name === status.activeTunnel) ??
    status.tunnels.find((t) => t.name === status.selectedTunnel) ??
    status.tunnels[0];
  const failed = status.state === 'failed';
  const color = connected ? colors.on : busy ? colors.busy : failed ? colors.bad : colors.off;
  const reconnecting = busy && status.error === 'connection_lost';

  const connect = (name: string) => LibreTunnel.connect(name).then(setStatus);
  const disconnect = () => {
    // A stop asked for while connecting waits until the attempt under way has ended.
    setWorking(busy ? m.cancelling : m.disconnecting);
    return LibreTunnel.disconnect()
      .then(setStatus)
      .finally(() => setWorking(null));
  };

  const mayConnect = owner && !!main && !status.needsPermission && (status.allowSwitch || main.name === status.selectedTunnel);
  const mayStop = owner && !!main && (connected || busy) && status.allowUserDisconnect;
  const action = connected || busy ? (mayStop ? m.disconnect : null) : mayConnect ? m.connect : null;

  const manage = (tunnel: Tunnel, event: GestureResponderEvent) => {
    const items: MenuItem[] = [];
    if (owner && status.allowSwitch && tunnel.name !== status.activeTunnel) {
      items.push({ label: connected ? m.switchTo : m.connect, onPress: () => void connect(tunnel.name) });
    }
    items.push({ label: m.rename, onPress: () => setRenaming({ name: tunnel.name, label: title(tunnel) }) });
    if (tunnel.addedByUser && tunnel.name !== status.activeTunnel) {
      items.push({ label: m.remove, onPress: () => void LibreTunnel.removeProfile(tunnel.name).then(setStatus) });
    }
    openMenu(event, items);
  };

  const sources: MenuItem[] = status.allowUserProfiles
    ? [
        { label: m.scan, onPress: () => void LibreTunnel.scanProfile().then(setStatus) },
        { label: m.signIn, onPress: () => setSigningIn(true) },
        { label: m.load, onPress: () => void LibreTunnel.pickProfile() },
        { label: m.manual, onPress: () => setAdding(true) },
      ]
    : [];
  const hints = [m.scanHint, m.signInHint, m.loadHint, m.manualHint];
  const form = adding || signingIn;

  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
      <StatusBar style="dark" />
      <View style={styles.header}>
        <Text style={styles.title}>{form ? m.add : 'Corp Libre VPN'}</Text>
        {!form && (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={m.more}
            style={styles.headerButton}
            onPress={(event) =>
              openMenu(event, [
                ...(sources.length
                  ? [{ label: `${m.add}  ›`, onPress: () => setMenu([{ label: m.add }, ...sources]) }]
                  : []),
                { label: m.about, separated: true, onPress: () => void Linking.openURL(PROJECT_URL) },
              ])
            }
          >
            <Text style={styles.headerLabel}>☰</Text>
          </Pressable>
        )}
      </View>
      <Menu items={menu} anchor={anchor} onClose={() => setMenu(null)} />

      {!form && main && (
        <Hero
          color={color}
          on={connected}
          title={reconnecting ? m.reconnecting : m.state[status.state]}
          detail={reconnecting ? m.detail.reconnecting : m.detail[status.state]}
          action={action}
          target={m.target(title(main))}
          onPress={() => (connected || busy ? disconnect() : connect(main.name))}
        />
      )}

      {/* A button that does nothing needs its reason on screen. */}
      {!form && owner && (connected || busy) && !status.allowUserDisconnect && (
        <Text style={styles.note}>{m.disconnectNotAllowed}</Text>
      )}

      {!form && status.error && !reconnecting && (
        <View style={styles.banner}>
          {status.failedStage > 0 && (
            <Text style={styles.bannerTitle}>{m.failedAt(m.steps[status.failedStage - 1])}</Text>
          )}
          <Text style={styles.bannerText}>{explain(status.error)}</Text>
          <Text style={styles.code}>{describe.code(status.error)}</Text>
        </View>
      )}
      {!owner && <Text style={styles.warning}>{m.notOwner}</Text>}
      {owner && status.needsPermission && <Button label={m.allow} onPress={() => LibreTunnel.requestPermission()} />}

      {!form && connected && (
        <Traffic key={status.connectedSince} rx={status.rxBytes} tx={status.txBytes} since={status.connectedSince} />
      )}
      {!form && connected && !!status.address && (
        <View style={styles.fact}>
          <Text style={styles.note}>{m.address}</Text>
          <Text style={styles.factValue}>{status.address}</Text>
        </View>
      )}

      {!form && connected && status.apps.length > 0 && (
        // Without this, "0 B" reads as a broken connection when the allowed apps are simply idle.
        <Text style={styles.note}>{m.onlyApps(status.apps.join(', '))}</Text>
      )}

      {!form && main && (
        <>
          <Text style={styles.section}>{m.connections}</Text>
          {status.tunnels.map((tunnel) => {
            const chosen = tunnel === main;
            const usable = owner && status.allowSwitch && !connected && !busy;
            return (
              <Pressable
                key={tunnel.name}
                style={[styles.row, chosen && { borderColor: color }]}
                disabled={chosen || !usable}
                onPress={() => connect(tunnel.name)}
                onLongPress={(event) => manage(tunnel, event)}
              >
                <View style={[styles.mark, { backgroundColor: chosen ? color : colors.line }]} />
                <View style={styles.name}>
                  <Text style={styles.tunnel}>{title(tunnel)}</Text>
                  {chosen && status.tunnels.length > 1 && (
                    <Text style={[styles.note, styles.chosen]}>{connected ? m.inUse : m.selected}</Text>
                  )}
                  <Text style={styles.note}>{subtitle(tunnel)}</Text>
                </View>
                <Pressable
                  accessibilityRole="button"
                  accessibilityLabel={`${m.more} ${title(tunnel)}`}
                  style={styles.rowButton}
                  onPress={(event) => manage(tunnel, event)}
                >
                  <Text style={styles.rowDots}>⋯</Text>
                </Pressable>
              </Pressable>
            );
          })}
        </>
      )}

      {!form && !main && (
        <View style={styles.welcome}>
          <Text style={styles.welcomeTitle}>{status.allowUserProfiles ? m.welcome : m.state.disconnected}</Text>
          <Text style={styles.welcomeText}>{status.allowUserProfiles ? m.empty : m.waiting}</Text>
          {sources.map((source, i) => (
            <Pressable key={source.label} accessibilityRole="button" style={styles.row} onPress={source.onPress}>
              <View style={styles.name}>
                <Text style={styles.tunnel}>{source.label}</Text>
                <Text style={styles.note}>{hints[i]}</Text>
              </View>
              <Text style={styles.rowDots}>›</Text>
            </Pressable>
          ))}
        </View>
      )}

      {!form && (status.managed || status.alwaysOn) && (
        <Text style={styles.note}>
          {[status.managed && m.managed, status.alwaysOn && m.alwaysOn].filter(Boolean).join(' ')}
        </Text>
      )}

      {status.allowUserProfiles && signingIn && (
        <AddSubscriber
          error={status.error ? explain(status.error) : null}
          onCancel={() => setSigningIn(false)}
          onAdd={(server, subscriber, password) =>
            LibreTunnel.addSubscriber(server, subscriber, password).then((next) => {
              setStatus(next);
              if (!next.error) setSigningIn(false);
            })
          }
        />
      )}
      {status.allowUserProfiles && adding && (
        <AddTunnel
          onCancel={() => setAdding(false)}
          onAdd={(name, content) =>
            LibreTunnel.addProfile(name, content).then((next) => {
              setStatus(next);
              // A rejected entry stays on screen so that it can be corrected.
              if (!next.error) setAdding(false);
            })
          }
        />
      )}

      {status.problems.map((p, i) => (
        <Text key={i} style={styles.warning}>
          {p.tunnel ? `${p.tunnel}: ` : ''}
          {explain(p.code)} {describe.code(p.code)}
        </Text>
      ))}

      <Progress
        visible={working !== null || (busy && !hidden)}
        title={working ?? (reconnecting ? m.reconnecting : m.state.connecting)}
        name={main && title(main)}
        detail={
          working
            ? undefined
            : reconnecting
              ? [status.failedStage > 0 && m.failedAt(m.steps[status.failedStage - 1]), m.detail.reconnecting]
                  .filter(Boolean)
                  .join('\n')
              : undefined
        }
        steps={
          working || main?.protocol !== 'n3iwf' ? undefined : { current: status.stage, since: status.attemptStarted }
        }
        actions={
          working
            ? []
            : [
                ...(mayStop ? [{ label: m.stop, onPress: () => void disconnect() }] : []),
                { label: m.close, onPress: () => setHidden(true) },
              ]
        }
        onBack={() => setHidden(true)}
      />

      <Modal visible={renaming !== null} transparent animationType="fade" onRequestClose={() => setRenaming(null)}>
        <View style={styles.backdrop}>
          <View style={styles.dialog}>
            <Text style={styles.tunnel}>{m.rename}</Text>
            <TextInput
              accessibilityLabel={m.fields.name}
              style={styles.input}
              value={renaming?.label ?? ''}
              onChangeText={(label) => setRenaming((r) => r && { ...r, label })}
              autoFocus
            />
            <View style={styles.actions}>
              <Button
                label={m.save}
                onPress={() => {
                  if (renaming) void LibreTunnel.renameProfile(renaming.name, renaming.label).then(setStatus);
                  setRenaming(null);
                }}
              />
              <Button quiet label={m.cancel} onPress={() => setRenaming(null)} />
            </View>
          </View>
        </View>
      </Modal>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: '#fff' },
  content: { padding: 20, paddingTop: 52, paddingBottom: 40, gap: 12 },
  header: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
  title: { fontSize: 20, fontWeight: '800', color: colors.brand },
  headerButton: { paddingHorizontal: 12, paddingVertical: 4 },
  headerLabel: { fontSize: 26, color: colors.action },
  banner: { backgroundColor: '#fef2f2', borderRadius: 12, padding: 12, gap: 4 },
  bannerText: { color: '#991b1b' },
  bannerTitle: { color: '#991b1b', fontWeight: '700' },
  code: { color: '#b91c1c', fontSize: 11 },
  section: { color: colors.muted, fontWeight: '600', marginTop: 8 },
  note: { color: colors.muted, fontSize: 13 },
  chosen: { color: colors.action, fontWeight: '700' },
  warning: { color: colors.bad },
  fact: { flexDirection: 'row', justifyContent: 'space-between', paddingHorizontal: 4 },
  factValue: { color: colors.ink, fontVariant: ['tabular-nums'] },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    borderWidth: 1,
    borderColor: colors.line,
    borderRadius: 14,
    padding: 14,
    gap: 12,
  },
  mark: { width: 10, height: 10, borderRadius: 5 },
  name: { flex: 1, gap: 2 },
  tunnel: { fontSize: 17, fontWeight: '600', color: colors.ink },
  rowButton: { paddingHorizontal: 8, paddingVertical: 4 },
  rowDots: { fontSize: 22, color: colors.muted },
  welcome: { gap: 12, paddingTop: 24 },
  welcomeTitle: { fontSize: 22, fontWeight: '800', color: colors.ink },
  welcomeText: { color: colors.text, marginBottom: 8 },
  backdrop: { flex: 1, justifyContent: 'center', padding: 24, backgroundColor: '#0005' },
  dialog: { backgroundColor: '#fff', borderRadius: 16, padding: 20, gap: 12 },
  input: { borderWidth: 1, borderColor: '#bbb', borderRadius: 8, paddingHorizontal: 12, paddingVertical: 8 },
  actions: { flexDirection: 'row', gap: 8 },
});
