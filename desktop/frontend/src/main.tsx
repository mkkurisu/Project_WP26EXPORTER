import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles/themes.css";
import "./styles/app.css";
import "./styles/modals.css";
import "./styles/chat.css";
import "./styles/media.css";
import "./styles/drawer.css";
import "./styles/lightbox.css";
import { SettingsProvider, useSettings } from "./settings/SettingsContext";
import { I18nProvider } from "./i18n";
import { Shell } from "./components/Shell";

function Root() {
  const { settings } = useSettings();
  return (
    <I18nProvider lang={settings.lang}>
      <Shell />
    </I18nProvider>
  );
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <SettingsProvider>
      <Root />
    </SettingsProvider>
  </StrictMode>,
);
