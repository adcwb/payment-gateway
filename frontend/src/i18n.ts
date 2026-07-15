// Minimal bilingual dictionary (en / zh), dependency-free — mirrors
// ai-gateway's frontend/src/i18n.ts pattern. Swap for react-i18next when the
// console grows (docs/design/09-web-console-and-checkout-widget.md).

export type Lang = "en" | "zh";

const LANG_KEY = "paygw_lang";

export function getLang(): Lang {
  const v = localStorage.getItem(LANG_KEY);
  return v === "zh" || v === "en" ? v : navigator.language.startsWith("zh") ? "zh" : "en";
}

export function setLang(lang: Lang) {
  localStorage.setItem(LANG_KEY, lang);
}

const dict: Record<string, { en: string; zh: string }> = {
  appName: { en: "payment-gateway Console", zh: "payment-gateway 控制台" },
  login: { en: "Sign in", zh: "登录" },
  loginHint: {
    en: "Enter the admin token configured in system.admin_token (PAYGW_ADMIN_TOKEN).",
    zh: "输入 system.admin_token（PAYGW_ADMIN_TOKEN）配置的管理令牌。",
  },
  loginTrust: {
    en: "Self-hosted — this token is verified against your own server, never sent anywhere else.",
    zh: "自托管——此令牌仅在您自己的服务器上验证，不会发送到其他任何地方。",
  },
  adminToken: { en: "Admin token", zh: "管理令牌" },
  loginTagline: {
    en: "Channels, routing rules, transactions, and refunds — one console for your payment orchestration layer.",
    zh: "渠道、路由规则、交易与退款——支付编排层的统一控制台。",
  },
  logout: { en: "Sign out", zh: "退出" },

  dashboard: { en: "Dashboard", zh: "仪表盘" },
  merchants: { en: "Merchants", zh: "商户" },
  stores: { en: "Stores", zh: "门店" },
  apiKeys: { en: "API Keys", zh: "API 密钥" },
  channels: { en: "Payment Channels", zh: "支付渠道" },
  routingRules: { en: "Routing Rules", zh: "路由规则" },
  transactions: { en: "Transactions", zh: "交易" },
  users: { en: "Users & Admin Keys", zh: "用户与管理密钥" },
  settings: { en: "Settings", zh: "设置" },

  name: { en: "Name", zh: "名称" },
  status: { en: "Status", zh: "状态" },
  enabled: { en: "Enabled", zh: "已启用" },
  disabled: { en: "Disabled", zh: "已停用" },
  actions: { en: "Actions", zh: "操作" },
  createdAt: { en: "Created", zh: "创建时间" },
  save: { en: "Save", zh: "保存" },
  cancel: { en: "Cancel", zh: "取消" },
  create: { en: "Create", zh: "新建" },
  delete: { en: "Delete", zh: "删除" },
  edit: { en: "Edit", zh: "编辑" },
  disableAction: { en: "Disable", zh: "禁用" },
  enableAction: { en: "Enable", zh: "启用" },
  refresh: { en: "Refresh", zh: "刷新" },
  loading: { en: "Loading…", zh: "加载中…" },
  noData: { en: "No data yet.", zh: "暂无数据。" },
  close: { en: "Close", zh: "关闭" },
  copy: { en: "Copy", zh: "复制" },
  copied: { en: "Copied", zh: "已复制" },

  defaultCountry: { en: "Default country", zh: "默认国家/地区" },
  defaultCurrency: { en: "Default currency", zh: "默认结算币种" },
  merchantId: { en: "Merchant", zh: "所属商户" },
  storeName: { en: "Store name", zh: "门店名称" },
  country: { en: "Country", zh: "国家/地区" },

  keyPrefix: { en: "Prefix", zh: "前缀" },
  lastUsed: { en: "Last used", zh: "最近使用" },
  secretShownOnce: {
    en: "This secret is shown only once — copy it now.",
    zh: "该密钥仅显示一次，请立即复制保存。",
  },
  revoke: { en: "Revoke", zh: "吊销" },

  channelKind: { en: "Kind", zh: "渠道类型" },
  sandboxMode: { en: "Sandbox mode", zh: "沙箱模式" },
  supportedMethods: { en: "Supported methods", zh: "支持的支付方式" },
  supportedRegions: { en: "Supported regions", zh: "支持的地区" },
  supportedCurrencies: { en: "Supported currencies", zh: "支持的币种" },
  supportsCrossBorder: { en: "Supports cross-border", zh: "支持跨境" },
  supportedIssuingRegions: { en: "Supported issuing regions", zh: "支持的发卡地区" },
  weight: { en: "Weight", zh: "权重" },
  credentials: { en: "Credentials", zh: "凭证" },
  credentialsUpdatedAt: { en: "Credentials last rotated", zh: "凭证最近更新时间" },
  platformLevel: { en: "Platform-level (all merchants)", zh: "平台级（所有商户可用）" },
  mode: { en: "Mode", zh: "模式" },
  health: { en: "Health", zh: "健康状态" },
  webhookUrl: { en: "Webhook URL", zh: "Webhook 地址" },
  usedByRulesHint: { en: "Referenced by a routing rule — remove it from every rule first", zh: "仍被路由规则引用，请先从规则中移除" },
  attempts: { en: "Routing attempts", zh: "路由尝试记录" },
  outcome: { en: "Outcome", zh: "结果" },
  latencyMs: { en: "Latency (ms)", zh: "耗时（毫秒）" },

  region: { en: "Region", zh: "地区" },
  methodType: { en: "Method type", zh: "支付方式" },
  crossBorderScope: { en: "Cross-border scope", zh: "跨境范围" },
  channelChain: { en: "Channel chain (fallback order)", zh: "渠道链（失败转移顺序）" },
  priority: { en: "Priority", zh: "优先级" },

  amount: { en: "Amount", zh: "金额" },
  currency: { en: "Currency", zh: "币种" },
  capturedAmount: { en: "Captured", zh: "已捕获" },
  settlementAmount: { en: "Settlement", zh: "结算金额" },
  cardIssuingCountry: { en: "Card issuing country", zh: "发卡国家/地区" },
  isCrossBorder: { en: "Cross-border", zh: "跨境" },
  channel: { en: "Channel", zh: "渠道" },
  channelReference: { en: "Channel reference", zh: "渠道流水号" },
  idempotencyKey: { en: "Idempotency key", zh: "幂等键" },
  failureReason: { en: "Failure reason", zh: "失败原因" },
  refund: { en: "Refund", zh: "退款" },
  viewDetail: { en: "View", zh: "查看" },

  email: { en: "Email", zh: "邮箱" },
  displayName: { en: "Display name", zh: "显示名称" },
  isPlatformAdmin: { en: "Platform admin", zh: "平台管理员" },
  role: { en: "Role", zh: "角色" },
  adminKeys: { en: "Admin API keys", zh: "管理员 API 密钥" },
  adminUsers: { en: "Admin users", zh: "管理员用户" },

  totalMerchants: { en: "Total merchants", zh: "商户总数" },
  totalChannels: { en: "Configured channels", zh: "已配置渠道" },
  totalTransactions: { en: "Transactions", zh: "交易笔数" },
  welcomeTitle: { en: "Welcome to payment-gateway", zh: "欢迎使用 payment-gateway" },
  welcomeBody: {
    en: "A self-hosted payment orchestration layer: multi-channel routing by region and cross-border status, a double-entry ledger, and a normalized webhook/event bus — one API in front of Stripe, Alipay, WeChat Pay, PayPal, UnionPay, and crypto processors.",
    zh: "自托管的支付编排层：按地区与跨境状态做多渠道路由、双式记账账本、统一的事件总线——用一套 API 统一对接 Stripe、支付宝、微信支付、PayPal、银联与加密货币处理商。",
  },
};

export function t(key: string, lang: Lang): string {
  return dict[key]?.[lang] ?? key;
}
