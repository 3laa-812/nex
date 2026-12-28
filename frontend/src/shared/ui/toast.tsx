"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { TONE_ICON, type Tone } from "./banner";
import { Icon } from "./icon";
import { IconButton } from "./icon-button";

export type ToastInput = {
  tone?: Tone;
  message: string;
  action?: { label: string; run: () => void };
};
type Item = ToastInput & { id: number };

const DISMISS_MS = 6000;
const Context = createContext<((toast: ToastInput) => void) | null>(null);

export function useToast() {
  const push = useContext(Context);
  if (!push) throw new Error("useToast needs <ToastProvider>");
  return push;
}

function Toast({
  item,
  closeLabel,
  onClose,
}: {
  item: Item;
  closeLabel: string;
  onClose: (id: number) => void;
}) {
  const { id, tone = "info", message, action } = item;
  const [paused, setPaused] = useState(false);
  // An error that offers an action stays until the user deals with it.
  const sticky = tone === "danger" && action !== undefined;
  useEffect(() => {
    if (sticky || paused) return;
    const timer = setTimeout(() => onClose(id), DISMISS_MS);
    return () => clearTimeout(timer);
  }, [id, sticky, paused, onClose]);
  return (
    <div
      className="nex-toast"
      data-tone={tone}
      role={tone === "danger" || tone === "warning" ? "alert" : "status"}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocus={() => setPaused(true)}
      onBlur={() => setPaused(false)}
    >
      <Icon name={TONE_ICON[tone]} />
      <span>{message}</span>
      {action && (
        <button
          type="button"
          className="nex-btn"
          data-variant="text"
          onClick={() => {
            action.run();
            onClose(id);
          }}
        >
          {action.label}
        </button>
      )}
      <IconButton icon="close" label={closeLabel} onClick={() => onClose(id)} />
    </div>
  );
}

export function ToastProvider({
  closeLabel,
  children,
}: {
  closeLabel: string;
  children: ReactNode;
}) {
  const [items, setItems] = useState<Item[]>([]);
  const next = useRef(0);
  const push = useCallback((toast: ToastInput) => {
    const id = ++next.current;
    setItems((all) => [...all, { ...toast, id }]);
  }, []);
  const close = useCallback(
    (id: number) => setItems((all) => all.filter((t) => t.id !== id)),
    [],
  );
  return (
    <Context.Provider value={push}>
      {children}
      <div className="nex-toasts">
        {items.map((item) => (
          <Toast key={item.id} item={item} closeLabel={closeLabel} onClose={close} />
        ))}
      </div>
    </Context.Provider>
  );
}
