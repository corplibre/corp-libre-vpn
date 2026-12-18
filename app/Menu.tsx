import { useEffect, useRef } from 'react';
import { Animated, Modal, Pressable, StyleSheet, Text, useWindowDimensions, View } from 'react-native';

/** An entry without `onPress` is a heading. `separated` draws a line above an entry. */
export type MenuItem = { label: string; onPress?: () => void; separated?: boolean };

/** Where the button that opened the menu is, in window coordinates. */
export type Anchor = { x: number; y: number; width: number; height: number };

const ROW = 52;

/** A drop-down that opens from its button, downwards unless there is no room. */
export function Menu(props: { items: MenuItem[] | null; anchor: Anchor | null; onClose: () => void }) {
  const { items, anchor, onClose } = props;
  const window = useWindowDimensions();
  const grow = useRef(new Animated.Value(0)).current;
  const open = items !== null && anchor !== null;

  useEffect(() => {
    if (!open) return grow.setValue(0);
    Animated.timing(grow, { toValue: 1, duration: 120, useNativeDriver: true }).start();
  }, [open, grow]);

  if (!open) return null;
  const up = anchor.y + anchor.height + items.length * ROW + 24 > window.height;
  const position = {
    right: Math.max(8, window.width - anchor.x - anchor.width),
    ...(up ? { bottom: window.height - anchor.y } : { top: anchor.y + anchor.height }),
    transformOrigin: up ? 'bottom right' : 'top right',
  };

  return (
    <Modal visible transparent animationType="none" statusBarTranslucent navigationBarTranslucent onRequestClose={onClose}>
      <Pressable style={StyleSheet.absoluteFill} onPress={onClose} />
      <Animated.View
        style={[
          styles.menu,
          position,
          { opacity: grow, transform: [{ scale: grow.interpolate({ inputRange: [0, 1], outputRange: [0.85, 1] }) }] },
        ]}
      >
        {items.map((item, index) =>
          !item.onPress ? (
            <Text key={item.label} accessibilityRole="header" style={styles.heading}>
              {item.label}
            </Text>
          ) : (
            <View key={item.label} style={item.separated && index > 0 ? styles.separated : undefined}>
              <Pressable
                accessibilityRole="menuitem"
                android_ripple={{ color: '#0001' }}
                style={styles.item}
                onPress={() => {
                  onClose();
                  item.onPress?.();
                }}
              >
                <Text style={styles.label}>{item.label}</Text>
              </Pressable>
            </View>
          ),
        )}
      </Animated.View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  menu: { position: 'absolute', backgroundColor: '#fff', borderRadius: 8, paddingVertical: 6, minWidth: 220, elevation: 8 },
  item: { paddingHorizontal: 20, paddingVertical: 14 },
  label: { fontSize: 16 },
  heading: { paddingHorizontal: 20, paddingTop: 10, paddingBottom: 4, fontSize: 13, color: '#64748b' },
  separated: { borderTopWidth: 1, borderTopColor: '#e2e8f0' },
});
