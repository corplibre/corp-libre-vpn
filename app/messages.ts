const en = {
  state: { disconnected: 'Disconnected', connecting: 'Connecting…', connected: 'Connected', failed: 'Failed' },
  managed: 'Configured by your administrator.',
  alwaysOn: 'Always-on VPN.',
  waiting: 'Waiting for configuration from your administrator.',
  notOwner: 'Your administrator has not assigned the VPN of this device to this app.',
  allow: 'Allow VPN',
  connect: 'Connect',
  disconnect: 'Disconnect',
  load: 'Load configuration file',
  remove: 'Delete',
  manual: 'Add manually',
  add: 'Add connection',
  more: 'More',
  about: 'About Libre Corp',
  signIn: 'Add as a subscriber',
  subscriber: { server: 'Registration server', id: 'Subscriber number', password: 'Password' },
  save: 'Save',
  cancel: 'Cancel',
  fields: {
    name: 'Name',
    privateKey: 'Private key',
    address: 'Address (e.g. 10.0.0.2/32)',
    dns: 'DNS (optional)',
    publicKey: 'Server public key',
    presharedKey: 'Preshared key (optional)',
    endpoint: 'Server (host:port)',
    allowedIps: 'Allowed IPs',
    keepalive: 'Keepalive seconds',
  },
  empty: 'No connections yet. Add one with ＋.',
  problem: 'Configuration problem',
};

const ja: typeof en = {
  state: { disconnected: '未接続', connecting: '接続中…', connected: '接続しています', failed: '失敗' },
  managed: '管理者から配布された設定です。',
  alwaysOn: '常時接続です。',
  waiting: '管理者の設定を待っています。',
  notOwner: 'この端末の VPN は、このアプリの担当ではありません。',
  allow: 'VPN を許可',
  connect: '接続',
  disconnect: '切断',
  load: '設定ファイルを読み込む',
  remove: '削除',
  manual: '手動で追加',
  add: '接続を追加',
  more: 'その他',
  about: 'Libre Corp について',
  signIn: '加入者として追加（認証）',
  subscriber: { server: '登録サーバー', id: '加入者番号', password: 'パスワード' },
  save: '保存',
  cancel: 'キャンセル',
  fields: {
    name: '名前',
    privateKey: '秘密鍵',
    address: 'アドレス（例 10.0.0.2/32）',
    dns: 'DNS（任意）',
    publicKey: 'サーバーの公開鍵',
    presharedKey: '事前共有鍵（任意）',
    endpoint: 'サーバー（ホスト:ポート）',
    allowedIps: '通すアドレス（AllowedIPs）',
    keepalive: 'キープアライブ（秒）',
  },
  empty: '接続先がありません。右上の ＋ から追加できます。',
  problem: '設定に問題があります',
};

const locale = Intl.DateTimeFormat().resolvedOptions().locale;

export const messages = locale.startsWith('ja') ? ja : en;

const reasons: Record<string, string> = locale.startsWith('ja')
  ? {
      registration_unreachable: '登録サーバーに届きません。社内の Wi-Fi につないで追加してください。',
      not_authenticated: '加入者番号かパスワードが違います。',
      hss_unavailable: '認証サーバーに問い合わせできません。少し待って試してください。',
      bad_request: '入力した内容を確認してください。',
      allowed_apps_not_installed: '対象のアプリ（Libre Corp）が入っていないため接続できません。',
    }
  : {
      registration_unreachable: 'The registration server cannot be reached. Add it on the office Wi-Fi.',
      not_authenticated: 'Wrong subscriber number or password.',
      hss_unavailable: 'The authentication server is not answering. Try again shortly.',
      bad_request: 'Check what you entered.',
      allowed_apps_not_installed: 'Libre Corp, the only app allowed through, is not installed.',
    };

/** The code stays visible, so that it can be reported to the administrator. */
export const describe = (code: string) => `${reasons[code] ?? messages.problem} (${code})`;
