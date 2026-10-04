import { createContext, useContext, useEffect, useMemo, useRef, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { getAccess } from "@/lib/api";
import { wsUrl } from "@/lib/config";
import { useToast } from "@/hooks/useToast";
import type { ChatMessage, WsEvent } from "@/types/api";

type Sock = {
  send: (conversationId: number, body: string) => boolean;
  typing: (conversationId: number) => void;
  read: (conversationId: number, lastMessageId: number) => void;
};

const Ctx = createContext<Sock>({
  send: () => false,
  typing: () => {},
  read: () => {},
});

export function ChatSocketProvider({ enabled, children }: { enabled: boolean; children: ReactNode }) {
  const qc = useQueryClient();
  const toast = useToast();
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (!enabled) return;
    const token = getAccess();
    if (!token) return;
    const accessToken = token;
    let closed = false;
    let retry = 0;
    let ping: number | undefined;

    function connect() {
      if (closed) return;
      const ws = new WebSocket(wsUrl(accessToken));
      wsRef.current = ws;
      ws.onopen = () => {
        retry = 0;
        ping = window.setInterval(() => {
          if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: "ping" }));
        }, 25000);
      };
      ws.onmessage = (ev) => {
        try {
          const e = JSON.parse(ev.data) as WsEvent;
          if (e.type === "message" && e.message) {
            qc.invalidateQueries({ queryKey: ["chat"] });
            qc.setQueryData(["chat", "messages", e.conversation_id], (old: ChatMessage[] | undefined) => {
              if (!old) return old;
              if (old.some((m) => m.id === e.message!.id)) return old;
              return [...old, e.message!];
            });
          }
          if (e.type === "error" && e.error) {
            toast(e.error, "err");
          }
          if (e.type === "notification") {
            qc.invalidateQueries({ queryKey: ["notifications"] });
            qc.invalidateQueries({ queryKey: ["matches"] });
            qc.invalidateQueries({ queryKey: ["requests"] });
          }
        } catch {
          /* ignore malformed frames */
        }
      };
      ws.onclose = () => {
        if (ping) window.clearInterval(ping);
        if (closed) return;
        const wait = Math.min(10000, 800 * 2 ** retry);
        retry += 1;
        window.setTimeout(connect, wait);
      };
    }

    connect();
    return () => {
      closed = true;
      if (ping) window.clearInterval(ping);
      wsRef.current?.close();
    };
  }, [enabled, qc, toast]);

  const api = useMemo<Sock>(
    () => ({
      send(conversationId, body) {
        const ws = wsRef.current;
        if (ws && ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "send", conversation_id: conversationId, body }));
          return true;
        }
        return false;
      },
      typing(conversationId) {
        const ws = wsRef.current;
        if (ws && ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "typing", conversation_id: conversationId }));
        }
      },
      read(conversationId, lastMessageId) {
        const ws = wsRef.current;
        if (ws && ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "read", conversation_id: conversationId, last_message_id: lastMessageId }));
        }
      },
    }),
    [],
  );

  return <Ctx.Provider value={api}>{children}</Ctx.Provider>;
}

export function useChatSocket() {
  return useContext(Ctx);
}
