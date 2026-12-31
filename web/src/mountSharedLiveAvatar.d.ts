export interface SharedUpdate {
  status: string;
  data: {
    botId: string;
    name: string;
    character: string;
    balance: number;
    total: number;
    title: string;
  } | null;
}
export declare function mountSharedLiveAvatar(
  host: HTMLElement,
  options: {
    botId: string;
    showcase?: boolean;
    rabbitSrc?: string;
    onUpdate?: (value: SharedUpdate) => void;
  },
): () => void;
