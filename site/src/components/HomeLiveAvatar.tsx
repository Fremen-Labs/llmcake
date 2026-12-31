import { useEffect, useRef } from "react";

export interface HomeBotData {
  botId: string;
  name: string;
  character: string;
  balance: number;
  total: number;
  title: string;
}

interface Props {
  botId: string;
  showcase?: boolean;
  rabbitSrc?: string;
  onUpdate?: (value: { status: string; data: HomeBotData | null }) => void;
}

export function HomeLiveAvatar(props: Props) {
  const host = useRef<HTMLDivElement>(null);
  const callback = useRef(props.onUpdate);

  useEffect(() => {
    callback.current = props.onUpdate;
  }, [props.onUpdate]);

  useEffect(() => {
    let cancelled = false;
    let unmount: (() => void) | null = null;
    const el = host.current;
    void import("../../../web/src/mountSharedLiveAvatar.js")
      .then((module) => {
        if (cancelled || !el) return;
        unmount = module.mountSharedLiveAvatar(el, {
          botId: props.botId,
          showcase: Boolean(props.showcase),
          rabbitSrc: props.rabbitSrc || "",
          onUpdate: (value) => callback.current?.(value),
        });
      })
      .catch(() => {
        if (!cancelled) callback.current?.({ status: "error", data: null });
      });
    return () => {
      cancelled = true;
      unmount?.();
    };
  }, [props.botId, props.showcase, props.rabbitSrc]);

  return <div ref={host} className="arcade-shared-live" data-testid="home-shared-live" />;
}
