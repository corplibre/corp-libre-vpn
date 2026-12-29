import { FlatList, Modal, Pressable, StyleSheet, Text, View } from 'react-native';
import entries from './licenses.json';
import { reflow } from './reflow';

// One row per paragraph: a single Text this long is too tall for Android to draw.
const rows = entries.flatMap((entry) => [
  { heading: true, text: entry.name },
  ...entry.text.split(/\n\s*\n/).map((text) => ({ heading: false, text: reflow(text) })),
]);

export function Licenses(props: { visible: boolean; title: string; close: string; onClose: () => void }) {
  return (
    <Modal visible={props.visible} animationType="slide" onRequestClose={props.onClose}>
      <View style={styles.header}>
        <Text accessibilityRole="header" style={styles.title}>
          {props.title}
        </Text>
        <Pressable accessibilityRole="button" hitSlop={12} onPress={props.onClose}>
          <Text style={styles.close}>{props.close}</Text>
        </Pressable>
      </View>
      <FlatList
        style={styles.list}
        data={rows}
        keyExtractor={(_, index) => String(index)}
        contentContainerStyle={styles.content}
        renderItem={({ item }) => <Text style={item.heading ? styles.name : styles.text}>{item.text}</Text>}
      />
    </Modal>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', paddingHorizontal: 20, paddingTop: 48, paddingBottom: 12 },
  title: { fontSize: 18, fontWeight: '600', flexShrink: 1 },
  close: { fontSize: 16, color: '#1d4ed8' },
  // The app draws edge to edge: end the list above the navigation bar (48dp with three buttons).
  list: { marginBottom: 48 },
  content: { paddingHorizontal: 20, paddingBottom: 16 },
  name: { fontSize: 15, fontWeight: '600', marginTop: 20, marginBottom: 8 },
  text: { fontSize: 12, color: '#334155', marginBottom: 8 },
});
