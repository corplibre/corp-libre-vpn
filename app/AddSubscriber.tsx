import { useState } from 'react';
import { StyleSheet, Text, TextInput, View } from 'react-native';

import { Button } from './Button';
import { messages as m } from './messages';

// A Japanese keyboard can produce full width letters and digits.
const half = (value: string) => value.normalize('NFKC').trim();

/** Demo only: sign in as a subscriber. The connection is accepted only if the HSS accepts it. */
export function AddSubscriber(props: {
  onAdd: (server: string, subscriber: string, password: string) => void;
  onCancel: () => void;
  error: string | null;
}) {
  const [server, setServer] = useState('192.168.210.178:51822');
  const [subscriber, setSubscriber] = useState('');
  const [password, setPassword] = useState('');
  const fields = [
    { label: m.subscriber.server, value: server, set: setServer, secret: false },
    { label: m.subscriber.id, value: subscriber, set: setSubscriber, secret: false },
    { label: m.subscriber.password, value: password, set: setPassword, secret: true },
  ];
  return (
    <View style={styles.form}>
      {fields.map((f) => (
        <View key={f.label}>
          <Text style={styles.label}>{f.label}</Text>
          <TextInput
            accessibilityLabel={f.label}
            style={styles.input}
            value={f.value}
            onChangeText={f.set}
            secureTextEntry={f.secret}
            keyboardType={f.label === m.subscriber.id ? 'number-pad' : 'default'}
            autoCapitalize="none"
            autoCorrect={false}
          />
        </View>
      ))}
      {props.error && <Text style={styles.error}>{props.error}</Text>}
      <View style={styles.actions}>
        <Button label={m.save} onPress={() => props.onAdd(half(server), half(subscriber), half(password))} />
        <Button quiet label={m.cancel} onPress={props.onCancel} />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  form: { gap: 8, borderTopWidth: 1, borderColor: '#ddd', paddingTop: 12 },
  label: { color: '#555' },
  input: { borderWidth: 1, borderColor: '#bbb', borderRadius: 8, paddingHorizontal: 12, paddingVertical: 8 },
  error: { color: '#a33' },
  actions: { flexDirection: 'row', gap: 8 },
});
