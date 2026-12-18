import { Pressable, StyleSheet, Text } from 'react-native';

type Props = { label: string; onPress: () => void; quiet?: boolean };

/** `quiet` is for actions that should not compete with the main one. */
export function Button({ label, onPress, quiet }: Props) {
  return (
    <Pressable accessibilityRole="button" style={[styles.button, quiet && styles.quiet]} onPress={onPress}>
      <Text style={[styles.label, quiet && styles.quietLabel]}>{label}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  button: { backgroundColor: '#1d4ed8', borderRadius: 10, paddingHorizontal: 16, paddingVertical: 12, alignItems: 'center' },
  quiet: { backgroundColor: 'transparent', borderWidth: 1, borderColor: '#94a3b8', paddingVertical: 8 },
  label: { color: '#fff', fontWeight: '600', fontSize: 15 },
  quietLabel: { color: '#1e293b' },
});
