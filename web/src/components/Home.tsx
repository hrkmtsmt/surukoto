import type { Copy } from "../i18n";
import { Closing } from "./Closing";
import { Commands } from "./Commands";
import { Faq } from "./Faq";
import { Features } from "./Features";
import { Footer } from "./Footer";
import { Header } from "./Header";
import { Hero } from "./Hero";
import { NotDoing } from "./NotDoing";
import { Why } from "./Why";

export function Home({ copy, otherLanguageHref }: { copy: Copy; otherLanguageHref: string }) {
  return (
    <div className="root">
      <Header copy={copy} otherLanguageHref={otherLanguageHref} />
      <main>
        <Hero copy={copy} />
        <Why copy={copy} />
        <Features copy={copy} />
        <NotDoing copy={copy} />
        <Commands copy={copy} />
        <Faq copy={copy} />
        <Closing copy={copy} />
      </main>
      <Footer copy={copy} otherLanguageHref={otherLanguageHref} />
    </div>
  );
}
