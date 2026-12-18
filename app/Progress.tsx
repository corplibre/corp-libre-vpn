import { useEffect, useState } from 'react';
import { ActivityIndicator, Modal, StyleSheet, Text, View } from 'react-native';

import { Button } from './Button';
import { messages as m } from './messages';
import { colors } from './theme';

/** What is in progress, over the rest of the screen: nothing else is worth touching meanwhile. */
export function Progress(props: {
  visible: boolean;
  title: string;
  name?: string;
  detail?: string;
  /** The steps of the attempt, the one under way (from 1; 0 for none yet), and when it began. */
  steps?: { current: number; since: number };
  actions: { label: string; onPress: () => void }[];
  onBack: () => void;
}) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!props.visible) return;
    const timer = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(timer);
  }, [props.visible]);
  const steps = props.steps;

  return (
    <Modal visible={props.visible} transparent animationType="fade" onRequestClose={props.onBack}>
      <View style={styles.backdrop}>
        <View style={styles.dialog} accessibilityViewIsModal accessibilityLiveRegion="polite">
          <ActivityIndicator size="large" color={colors.busy} />
          <Text style={styles.title} testID="progress">
            {props.title}
          </Text>
          {!!props.name && <Text style={styles.name}>{props.name}</Text>}
          {!!props.detail && <Text style={styles.detail}>{props.detail}</Text>}
          {steps && (
            <View style={styles.steps}>
              {m.steps.map((label, i) => {
                const done = i + 1 < steps.current;
                const active = i + 1 === steps.current;
                return (
                  <View key={label} style={styles.step}>
                    <Text style={[styles.mark, done && styles.done, active && styles.active]}>
                      {done ? '✓' : active ? '●' : '○'}
                    </Text>
                    <Text style={[styles.label, active && styles.current]}>{label}</Text>
                  </View>
                );
              })}
              {steps.since > 0 && (
                <Text style={styles.elapsed}>{m.elapsed(Math.max(0, Math.floor((now - steps.since) / 1000)))}</Text>
              )}
            </View>
          )}
          {props.actions.map((action) => (
            <Button key={action.label} quiet label={action.label} onPress={action.onPress} />
          ))}
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, justifyContent: 'center', padding: 32, backgroundColor: '#0f172a99' },
  dialog: { backgroundColor: '#fff', borderRadius: 20, padding: 24, gap: 12, alignItems: 'stretch' },
  title: { fontSize: 22, fontWeight: '800', color: colors.ink, textAlign: 'center' },
  name: { fontSize: 16, color: colors.text, textAlign: 'center' },
  detail: { color: colors.muted, textAlign: 'center' },
  steps: { gap: 6, paddingVertical: 4 },
  step: { flexDirection: 'row', alignItems: 'center', gap: 10 },
  mark: { width: 18, textAlign: 'center', color: colors.muted },
  done: { color: colors.on },
  active: { color: colors.busy },
  label: { flexShrink: 1, color: colors.muted },
  current: { color: colors.ink, fontWeight: '700' },
  elapsed: { color: colors.muted, textAlign: 'center', paddingTop: 4 },
});
