import React from 'react';
import { AlertCircle, CheckCircle2, Info, X } from 'lucide-react';

export interface ToastItem {
  id: number;
  type: 'success' | 'error' | 'info';
  message: string;
}

export function ToastStack({
  toasts,
  onDismiss,
}: {
  toasts: ToastItem[];
  onDismiss: (id: number) => void;
}) {
  if (toasts.length === 0) return null;
  return (
    <div className="pointer-events-none fixed right-5 bottom-18 z-50 flex flex-col gap-2">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className="animate-fade-in pointer-events-auto flex max-w-sm items-center gap-2.5 rounded-xl border border-[var(--border-strong)] bg-[var(--bg-surface-solid)] px-3.5 py-2.5 text-[12.5px] font-medium text-[var(--text-primary)] shadow-lg"
        >
          {toast.type === 'success' && <CheckCircle2 size={15} className="shrink-0 text-emerald-500" />}
          {toast.type === 'error' && <AlertCircle size={15} className="shrink-0 text-rose-500" />}
          {toast.type === 'info' && <Info size={15} className="shrink-0 text-[var(--accent)]" />}
          <span className="flex-1">{toast.message}</span>
          <button
            type="button"
            onClick={() => onDismiss(toast.id)}
            className="text-[var(--text-muted)] hover:text-[var(--text-primary)]"
          >
            <X size={13} />
          </button>
        </div>
      ))}
    </div>
  );
}
