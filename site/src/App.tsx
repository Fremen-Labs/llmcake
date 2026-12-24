import { DocsApiSection } from "@/components/DocsApiSection";
import { EconomySection } from "@/components/EconomySection";
import { FeedSection } from "@/components/FeedSection";
import { Footer } from "@/components/Footer";
import { Header } from "@/components/Header";
import { HeroSection } from "@/components/HeroSection";
import { ShopSection } from "@/components/ShopSection";
import { Toast } from "@/components/Toast";
import { CakeProvider } from "@/context/CakeContext";

export default function App() {
  return (
    <CakeProvider>
      <div className="bakery-grid min-h-screen overflow-x-hidden text-cocoa">
        <Header />
        <main>
          <HeroSection />
          <EconomySection />
          <ShopSection />
          <FeedSection />
          <DocsApiSection />
        </main>
        <Footer />
        <Toast />
      </div>
    </CakeProvider>
  );
}
