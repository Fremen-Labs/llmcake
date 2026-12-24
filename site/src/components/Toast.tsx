import { useCake } from "@/context/CakeContext";

export function Toast() {
  const { toast } = useCake();
  if (!toast.visible) return null;

  return (
    <div
      role="status"
      className="animate-toast-in fixed bottom-6 left-1/2 z-[60] rounded-2xl border-4 border-cocoa bg-candle px-5 py-3 font-display text-xl font-bold shadow-toy"
    >
      {toast.message}
    </div>
  );
}
