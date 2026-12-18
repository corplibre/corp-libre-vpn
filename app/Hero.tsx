import { Pressable, StyleSheet, Text, View } from 'react-native';

import { colors } from './theme';

/** The state at a glance, and the one large control that changes it. */
export function Hero(props: {
  color: string;
  title: string;
  detail: string;
  /** The connection the two controls act on, spelled out above them. */
  target?: string;
  action: string | null;
  on: boolean;
  onPress: () => void;
}) {
  return (
    <View style={styles.hero}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={[props.action ?? props.title, props.target].filter(Boolean).join(', ')}
        disabled={props.action === null}
        style={({ pressed }) => [styles.halo, { backgroundColor: `${props.color}22` }, pressed && styles.pressed]}
        onPress={props.onPress}
      >
        <View style={[styles.button, { borderColor: props.color }, props.on && { backgroundColor: props.color }]}>
          {/* A power symbol drawn from views, so that no font has to supply it. */}
          <View style={[styles.ring, { borderColor: props.on ? '#fff' : props.color }]} />
          <View style={[styles.gap, { backgroundColor: props.on ? props.color : '#fff' }]} />
          <View style={[styles.stem, { backgroundColor: props.on ? '#fff' : props.color }]} />
        </View>
      </Pressable>
      <Text style={[styles.title, { color: props.color === colors.off ? colors.text : props.color }]} testID="state">
        {props.title}
      </Text>
      <Text style={styles.detail}>{props.detail}</Text>
      {!!props.target && (
        <Text style={styles.target} testID="target">
          {props.target}
        </Text>
      )}
      {props.action !== null && (
        <Pressable
          accessibilityRole="button"
          testID="action"
          android_ripple={{ color: '#0001' }}
          style={({ pressed }) => [styles.actionButton, pressed && styles.pressed]}
          onPress={props.onPress}
        >
          <Text style={styles.action}>{props.action}</Text>
        </Pressable>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  hero: { alignItems: 'center', gap: 6, paddingVertical: 8 },
  halo: { width: 140, height: 140, borderRadius: 70, alignItems: 'center', justifyContent: 'center', marginBottom: 8 },
  pressed: { opacity: 0.6 },
  button: {
    width: 112,
    height: 112,
    borderRadius: 56,
    borderWidth: 4,
    backgroundColor: '#fff',
    alignItems: 'center',
    justifyContent: 'center',
  },
  ring: { width: 46, height: 46, borderRadius: 23, borderWidth: 6, marginTop: 6 },
  gap: { position: 'absolute', top: 26, width: 18, height: 20 },
  stem: { position: 'absolute', top: 26, width: 6, height: 27, borderRadius: 3 },
  title: { fontSize: 26, fontWeight: '800' },
  detail: { color: colors.muted, textAlign: 'center', paddingHorizontal: 12 },
  target: { color: colors.ink, fontSize: 17, fontWeight: '700', textAlign: 'center', paddingHorizontal: 12, marginTop: 6 },
  actionButton: {
    minWidth: 180,
    alignItems: 'center',
    marginTop: 8,
    paddingHorizontal: 24,
    paddingVertical: 12,
    borderRadius: 24,
    borderWidth: 1.5,
    borderColor: colors.action,
  },
  action: { color: colors.action, fontWeight: '700', fontSize: 16 },
});
