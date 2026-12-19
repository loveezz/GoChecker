import React from 'react';
import {
  ArrowLeftRight,
  AtSign,
  AudioLines,
  BarChart3,
  Bookmark,
  Bot,
  Box,
  Briefcase,
  Building2,
  Camera,
  CandlestickChart,
  CircleDollarSign,
  Clapperboard,
  Cloud,
  Coins,
  Compass,
  Cpu,
  CreditCard,
  Crown,
  Dices,
  Disc,
  Film,
  Flame,
  Gamepad,
  Gamepad2,
  GitBranch,
  GitMerge,
  Globe,
  HardDrive,
  Hexagon,
  Home,
  Inbox,
  LayoutGrid,
  Link,
  Lock,
  LockKeyhole,
  Mail,
  Megaphone,
  MessageCircle,
  MessageSquare,
  Music,
  Package,
  Palette,
  PlayCircle,
  Presentation,
  Search,
  Send,
  Server,
  Shield,
  ShieldAlert,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  Spade,
  Sparkles,
  Store,
  Sun,
  Swords,
  Tag,
  TrendingUp,
  Trophy,
  Tv,
  Users,
  Video,
  Wallet,
  Waves,
  Zap,
  type LucideProps,
} from 'lucide-react';

const iconMap: Record<string, React.ComponentType<LucideProps>> = {
  'arrow-left-right': ArrowLeftRight,
  'at-sign': AtSign,
  'audio-lines': AudioLines,
  'bar-chart-3': BarChart3,
  bookmark: Bookmark,
  bot: Bot,
  box: Box,
  briefcase: Briefcase,
  'building-2': Building2,
  camera: Camera,
  'candlestick-chart': CandlestickChart,
  'circle-dollar-sign': CircleDollarSign,
  clapperboard: Clapperboard,
  cloud: Cloud,
  coins: Coins,
  compass: Compass,
  cpu: Cpu,
  'credit-card': CreditCard,
  crown: Crown,
  dices: Dices,
  disc: Disc,
  film: Film,
  flame: Flame,
  gamepad: Gamepad,
  'gamepad-2': Gamepad2,
  'git-branch': GitBranch,
  'git-merge': GitMerge,
  globe: Globe,
  'hard-drive': HardDrive,
  hex: Hexagon,
  home: Home,
  inbox: Inbox,
  'layout-grid': LayoutGrid,
  link: Link,
  lock: Lock,
  'lock-keyhole': LockKeyhole,
  mail: Mail,
  megaphone: Megaphone,
  'message-circle': MessageCircle,
  'message-square': MessageSquare,
  music: Music,
  package: Package,
  palette: Palette,
  'play-circle': PlayCircle,
  presentation: Presentation,
  search: Search,
  send: Send,
  server: Server,
  shield: Shield,
  'shield-alert': ShieldAlert,
  'shield-check': ShieldCheck,
  'shopping-bag': ShoppingBag,
  'shopping-cart': ShoppingCart,
  spade: Spade,
  sparkles: Sparkles,
  stars: Sparkles,
  store: Store,
  sun: Sun,
  swords: Swords,
  tag: Tag,
  'trending-up': TrendingUp,
  trophy: Trophy,
  tv: Tv,
  users: Users,
  video: Video,
  wallet: Wallet,
  waves: Waves,
  zap: Zap,
};

export function DynamicIcon({ name, ...props }: { name: string } & LucideProps) {
  const Icon = iconMap[name] ?? Globe;
  return <Icon {...props} />;
}

export function ServiceIconBadge({
  iconKey,
  accentColor,
  size = 'sm',
}: {
  iconKey: string;
  accentColor: string;
  size?: 'sm' | 'md';
}) {
  const dim = size === 'sm' ? 'h-5 w-5 rounded-[6px]' : 'h-7 w-7 rounded-lg';
  const iconSize = size === 'sm' ? 12 : 15;
  return (
    <span
      className={`${dim} inline-flex shrink-0 items-center justify-center`}
      style={{
        backgroundColor: `${accentColor}1a`,
        color: accentColor,
      }}
    >
      <DynamicIcon name={iconKey} size={iconSize} strokeWidth={2.2} />
    </span>
  );
}

/** Crisp minimal brand avatar rendered locally via inline SVG. */
export function MarcheckerLogo({ size = 34 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 40 40" fill="none" xmlns="http://www.w3.org/2000/svg" className="shrink-0">
      <rect width="40" height="40" rx="12" fill="url(#mc_grad)" />
      <rect x="0.75" y="0.75" width="38.5" height="38.5" rx="11.25" stroke="white" strokeOpacity="0.28" strokeWidth="1.5" />
      <path
        d="M21.8 8.8L12.6 21.4H19.4L18.2 31.2L27.4 18.6H20.6L21.8 8.8Z"
        fill="white"
        fillOpacity="0.96"
        stroke="white"
        strokeWidth="0.6"
        strokeLinejoin="round"
      />
      <circle cx="29.5" cy="11.5" r="2.2" fill="#E9D5FF" />
      <defs>
        <linearGradient id="mc_grad" x1="0" y1="0" x2="40" y2="40" gradientUnits="userSpaceOnUse">
          <stop stopColor="#8B5CF6" />
          <stop offset="1" stopColor="#5B21B6" />
        </linearGradient>
      </defs>
    </svg>
  );
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

export function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms} ms`;
  if (ms < 60000) return `${(ms / 1000).toFixed(1)} s`;
  const m = Math.floor(ms / 60000);
  const s = Math.floor((ms % 60000) / 1000);
  return `${m}m ${s}s`;
}

export function formatDateTime(iso: string): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
}
