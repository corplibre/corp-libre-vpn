import { useEffect, useRef, useState } from 'react';
import { StyleSheet, Text, View } from 'react-native';

import { messages as m } from './messages';
import { colors } from './theme';

const SAMPLES = 40;

export const size = (bytes: number) =>
  bytes < 1024
    ? `${Math.round(bytes)} B`
    : bytes < 1048576
      ? `${(bytes / 1024).toFixed(1)} KB`
      : bytes < 1073741824
        ? `${(bytes / 1048576).toFixed(1)} MB`
        : `${(bytes / 1073741824).toFixed(2)} GB`;

const pad = (n: number) => String(n).padStart(2, '0');
const elapsed = (millis: number) => {
  const s = Math.max(0, Math.floor(millis / 1000));
  return `${pad(Math.floor(s / 3600))}:${pad(Math.floor(s / 60) % 60)}:${pad(s % 60)}`;
};

type Sample = { rx: number; tx: number };

/** Live figures of the running tunnel. Speeds are worked out from the totals as they arrive. */
export function Traffic(props: { rx: number; tx: number; since: number }) {
  const [now, setNow] = useState(Date.now());
  const [samples, setSamples] = useState<Sample[]>([]);
  const last = useRef({ rx: props.rx, tx: props.tx, at: Date.now() });
  const totals = useRef(props);
  totals.current = props;

  useEffect(() => {
    const tick = setInterval(() => {
      const at = Date.now();
      const seconds = Math.max(0.5, (at - last.current.at) / 1000);
      const { rx, tx } = totals.current;
      const sample = { rx: Math.max(0, rx - last.current.rx) / seconds, tx: Math.max(0, tx - last.current.tx) / seconds };
      last.current = { rx, tx, at };
      setNow(at);
      setSamples((all) => [...all.slice(1 - SAMPLES), sample]);
    }, 1000);
    return () => clearInterval(tick);
  }, []);

  const current = samples[samples.length - 1] ?? { rx: 0, tx: 0 };
  const peak = Math.max(1024, ...samples.map((s) => Math.max(s.rx, s.tx)));
  const bars = [...Array<Sample>(SAMPLES - samples.length).fill({ rx: 0, tx: 0 }), ...samples];

  return (
    <View style={styles.box}>
      <View style={styles.row}>
        <Figure label={m.download} value={`${size(current.rx)}/s`} total={size(props.rx)} color={colors.down} />
        <Figure label={m.upload} value={`${size(current.tx)}/s`} total={size(props.tx)} color={colors.up} />
      </View>
      <View style={styles.graph} accessibilityLabel={m.graph}>
        {bars.map((s, i) => (
          <View key={i} style={styles.column}>
            <View style={[styles.bar, { height: (s.rx / peak) * 44, backgroundColor: colors.down }]} />
            <View style={[styles.bar, { height: (s.tx / peak) * 44, backgroundColor: colors.up }]} />
          </View>
        ))}
      </View>
      {props.since > 0 && (
        <View style={styles.line}>
          <Text style={styles.label}>{m.duration}</Text>
          <Text style={styles.value}>{elapsed(now - props.since)}</Text>
        </View>
      )}
    </View>
  );
}

function Figure(props: { label: string; value: string; total: string; color: string }) {
  return (
    <View style={styles.figure}>
      <View style={styles.legend}>
        <View style={[styles.key, { backgroundColor: props.color }]} />
        <Text style={styles.label}>{props.label}</Text>
      </View>
      <Text style={styles.speed}>{props.value}</Text>
      <Text style={styles.label}>{m.total(props.total)}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  box: { backgroundColor: colors.panel, borderRadius: 16, padding: 16, gap: 12 },
  row: { flexDirection: 'row', gap: 12 },
  figure: { flex: 1, gap: 2 },
  legend: { flexDirection: 'row', alignItems: 'center', gap: 6 },
  key: { width: 8, height: 8, borderRadius: 4 },
  speed: { fontSize: 22, fontWeight: '700', color: colors.ink, fontVariant: ['tabular-nums'] },
  graph: { height: 44, flexDirection: 'row', alignItems: 'flex-end', gap: 2 },
  column: { flex: 1, flexDirection: 'row', alignItems: 'flex-end', gap: 1 },
  bar: { flex: 1, minHeight: 1, borderRadius: 1 },
  line: { flexDirection: 'row', justifyContent: 'space-between' },
  label: { color: colors.muted, fontSize: 13 },
  value: { color: colors.ink, fontVariant: ['tabular-nums'] },
});
