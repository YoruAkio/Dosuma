import { useState } from "react";
import { AppearancePicker, ThemePicker } from "./Appearance";
import { Dropdown } from "./Dropdown";
import { Icon } from "./Icon";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { Badge } from "./ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "./ui/card";
import { Separator } from "./ui/separator";
import { Checkbox } from "./ui/checkbox";
import { Switch } from "./ui/switch";
import type { SettingsTab } from "./PageHeader";
import {
  APP_VERSION,
  DEFAULT_FONT,
  DEFAULT_ZOOM,
  MAX_ZOOM,
  MIN_ZOOM,
  type Appearance,
  type FontChoice,
  type Settings,
  type ThemeId,
} from "../settings";
import type { Theme } from "../theme";

export interface DetectedClientView {
  id: string;
  name: string;
  type: string;
  os: string;
  executable: string;
  songsPath: string;
  dataPath: string;
  isRunning: boolean;
}

export function SettingsPage({
  appName = "Dosuma",
  activeTab = "general",
  settings,
  fonts,
  theme,
  clients = [],
  protocolRegistered = false,
  protocolIsDefault = true,
  onFont,
  onZoom,
  onAppearance,
  onLightTheme,
  onDarkTheme,
  onReset,
  onUpdateSettings,
  onToggleProtocol,
  onOpenDefaultApps,
  onTestOAuth,
  onRefreshClients,
  onCheckForUpdates,
}: {
  appName?: string;
  activeTab?: SettingsTab;
  settings: Settings;
  fonts: readonly FontChoice[];
  theme: Theme;
  clients?: DetectedClientView[];
  protocolRegistered?: boolean;
  protocolIsDefault?: boolean;
  onFont: (font: FontChoice) => void;
  onZoom: (zoom: number) => void;
  onAppearance: (appearance: Appearance) => void;
  onLightTheme: (themeId: ThemeId) => void;
  onDarkTheme: (themeId: ThemeId) => void;
  onReset: () => void;
  onUpdateSettings: (patch: Partial<Settings>) => void;
  onToggleProtocol?: (register: boolean) => void;
  onOpenDefaultApps?: () => void;
  onTestOAuth?: (clientId: string, clientSecret: string) => Promise<boolean>;
  onRefreshClients?: () => void;
  onCheckForUpdates?: () => void;
}) {
  const activeThemeId = settings.appearance === "dark" ? settings.darkTheme : settings.lightTheme;
  const zoomPercent = Math.max(
    0,
    Math.min(100, ((settings.zoom - MIN_ZOOM) / (MAX_ZOOM - MIN_ZOOM)) * 100),
  );

  const [testingOAuth, setTestingOAuth] = useState(false);
  const [oauthResult, setOauthResult] = useState<string | null>(null);

  const handleTestOAuth = async () => {
    if (!onTestOAuth) return;
    setTestingOAuth(true);
    setOauthResult(null);
    try {
      const ok = await onTestOAuth(settings.osuClientId, settings.osuClientSecret);
      setOauthResult(ok ? "Connected successfully to osu! API v2!" : "Authentication failed.");
    } catch (e: any) {
      setOauthResult(e?.message || "Connection failed.");
    } finally {
      setTestingOAuth(false);
    }
  };

  return (
    <div className="p-6 max-w-3xl mx-auto flex flex-col gap-6">
      {/* Tab: General */}
      {activeTab === "general" && (
        <>
          <div className="flex flex-col gap-1">
            <h1 className="text-2xl font-bold tracking-tight m-0">General</h1>
            <p className="text-sm m-0" style={{ color: theme.mutedForeground }}>
              Core preferences and application metadata.
            </p>
          </div>

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Interface Scale</CardTitle>
              <CardDescription>
                Adjust zoom level (shortcuts: Ctrl/Cmd +, -, and 0).
              </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
              <div className="flex items-center justify-between gap-4">
                <span className="text-sm font-medium" style={{ color: theme.foreground }}>
                  Zoom
                </span>
                <span className="text-xs font-mono" style={{ color: theme.mutedForeground }}>
                  {settings.zoom}%
                </span>
              </div>
              <input
                type="range"
                min={MIN_ZOOM}
                max={MAX_ZOOM}
                step={5}
                value={settings.zoom}
                onChange={(e) => onZoom(Number(e.target.value))}
                aria-label="Interface zoom"
                className="w-full accent-primary cursor-pointer"
                style={{
                  accentColor: theme.primary,
                  background: `linear-gradient(to right, ${theme.primary} 0%, ${theme.primary} ${zoomPercent}%, ${theme.border} ${zoomPercent}%, ${theme.border} 100%)`,
                }}
              />
              <div
                className="flex justify-between text-xs"
                style={{ color: theme.mutedForeground }}
              >
                <span>{MIN_ZOOM}%</span>
                <span>{DEFAULT_ZOOM}% (default)</span>
                <span>{MAX_ZOOM}%</span>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Download Preferences</CardTitle>
              <CardDescription>Configure concurrency and default options.</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
              <div className="flex items-center justify-between gap-4">
                <div>
                  <div className="text-sm font-medium" style={{ color: theme.foreground }}>
                    Max Concurrent Downloads
                  </div>
                  <div className="text-xs opacity-70" style={{ color: theme.mutedForeground }}>
                    Number of beatmaps to stream simultaneously (1 - 5).
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  {[1, 2, 3, 4, 5].map((n) => (
                    <button
                      key={n}
                      onClick={() => onUpdateSettings({ maxConcurrentDownloads: n })}
                      className="size-8 rounded-lg text-xs font-bold transition-all"
                      style={{
                        background:
                          (settings.maxConcurrentDownloads || 3) === n
                            ? theme.primary
                            : theme.secondary,
                        color:
                          (settings.maxConcurrentDownloads || 3) === n
                            ? theme.primaryForeground
                            : theme.foreground,
                      }}
                    >
                      {n}
                    </button>
                  ))}
                </div>
              </div>

              <Separator />

              <div className="flex items-center justify-between gap-4">
                <div>
                  <div className="text-sm font-medium" style={{ color: theme.foreground }}>
                    Default to "No Video"
                  </div>
                  <div className="text-xs opacity-70" style={{ color: theme.mutedForeground }}>
                    Automatically select mini / no-video downloads to save disk and bandwidth.
                  </div>
                </div>
                <Switch
                  aria-label='Default to "No Video"'
                  checked={settings.defaultNoVideo}
                  onCheckedChange={(checked) => onUpdateSettings({ defaultNoVideo: checked })}
                  showStateText
                />
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Updates</CardTitle>
              <CardDescription>Keep {appName} up to date.</CardDescription>
            </CardHeader>
            <CardContent className="flex items-center justify-between gap-4 text-sm">
              <div className="flex items-center gap-2">
                <span style={{ color: theme.mutedForeground }}>Version</span>
                <span className="font-mono text-xs" style={{ color: theme.foreground }}>
                  v{APP_VERSION}
                </span>
              </div>
              <Button
                variant="outline"
                size="sm"
                onClick={onCheckForUpdates}
                disabled={!onCheckForUpdates}
                className="h-8 text-xs flex items-center gap-1.5"
              >
                <Icon name="refresh" size={13} />
                <span>Check for Updates</span>
              </Button>
            </CardContent>
          </Card>

          <div className="flex items-center justify-between px-1 text-xs">
            <span style={{ color: theme.mutedForeground }}>
              Restore all settings to their defaults.
            </span>
            <Button
              variant="ghost"
              size="sm"
              onClick={onReset}
              className="h-8 text-xs"
              style={{ color: theme.mutedForeground }}
            >
              Reset Preferences
            </Button>
          </div>
        </>
      )}

      {/* Tab: osu! Clients & API */}
      {activeTab === "osu" && (
        <>
          <div className="flex flex-col gap-1">
            <h1 className="text-2xl font-bold tracking-tight m-0">osu! Clients & Protocol</h1>
            <p className="text-sm m-0" style={{ color: theme.mutedForeground }}>
              Manage detected game clients, auto-import destination, and deep link associations.
            </p>
          </div>

          {/* Detected Clients */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <div>
                <CardTitle className="text-base">Detected Clients</CardTitle>
                <CardDescription>
                  Select target client for automated beatmap imports.
                </CardDescription>
              </div>
              {onRefreshClients && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={onRefreshClients}
                  className="h-8 text-xs flex items-center gap-1.5"
                >
                  <Icon name="refresh" size={13} />
                  <span>Rescan</span>
                </Button>
              )}
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
              {clients.length === 0 ? (
                <div className="p-5 rounded-2xl bg-secondary/50 text-center text-xs opacity-75">
                  No osu! installations automatically detected. Specify a custom Songs folder below.
                </div>
              ) : (
                clients.map((c) => {
                  const isSelected =
                    settings.activeClientId === c.id ||
                    (!settings.activeClientId && clients[0]?.id === c.id);
                  return (
                    <div
                      key={c.id}
                      onClick={() => onUpdateSettings({ activeClientId: c.id })}
                      className="flex items-center justify-between p-3.5 rounded-2xl cursor-pointer transition-all duration-150"
                      style={{
                        background: isSelected ? theme.accent : theme.secondary,
                        color: theme.foreground,
                      }}
                    >
                      <div className="flex items-center gap-3">
                        <div
                          className="size-8 rounded-lg flex items-center justify-center shrink-0"
                          style={{
                            background: isSelected ? theme.primary : theme.secondary,
                            color: isSelected ? theme.primaryForeground : theme.foreground,
                          }}
                        >
                          <Icon name="gamepad" size={16} />
                        </div>
                        <div>
                          <div className="flex items-center gap-2">
                            <span
                              className="font-semibold text-sm"
                              style={{ color: theme.foreground }}
                            >
                              {c.name}
                            </span>
                            <Badge variant="outline">{c.type}</Badge>
                            {c.isRunning && (
                              <span className="flex items-center gap-1 text-[11px] text-emerald-400 font-medium">
                                <span className="size-1.5 rounded-full bg-emerald-400 animate-pulse" />
                                Running
                              </span>
                            )}
                          </div>
                          <div
                            className="text-[11px] opacity-60 font-mono mt-0.5 line-clamp-1"
                            style={{ color: theme.mutedForeground }}
                          >
                            {c.songsPath || c.executable || c.dataPath}
                          </div>
                        </div>
                      </div>

                      {isSelected && (
                        <div className="text-primary pr-1">
                          <Icon name="check" size={18} color={theme.primary} />
                        </div>
                      )}
                    </div>
                  );
                })
              )}

              <Separator className="my-1" />

              <div className="flex flex-col gap-2 pt-1">
                <label className="text-sm font-medium" style={{ color: theme.foreground }}>
                  Custom Songs Directory (Optional)
                </label>
                <Input
                  value={settings.customSongsPath || ""}
                  placeholder="e.g. /home/user/Games/osu/Songs or D:\osu!\Songs"
                  onChange={(e) => onUpdateSettings({ customSongsPath: e.target.value })}
                  className="h-9 text-xs font-mono"
                />
                <p className="text-[11px] opacity-60 m-0" style={{ color: theme.mutedForeground }}>
                  If your osu! Songs folder is on a secondary disk or wine prefix, paste its path
                  here.
                </p>
              </div>
            </CardContent>
          </Card>

          {/* Import & Protocol Settings */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Automation & Deep Linking</CardTitle>
              <CardDescription>
                Manage automated ingestion and system URL protocols.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
              <div className="flex items-center justify-between gap-4">
                <div>
                  <div className="text-sm font-medium" style={{ color: theme.foreground }}>
                    Auto-Import into Game
                  </div>
                  <div className="text-xs opacity-70" style={{ color: theme.mutedForeground }}>
                    Instantly copy or launch .osz into the active client once download finishes.
                  </div>
                </div>
                <Checkbox
                  checked={settings.autoImport}
                  onCheckedChange={(checked) => onUpdateSettings({ autoImport: checked })}
                />
              </div>

              <Separator />

              <div className="flex items-center justify-between gap-4">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-medium" style={{ color: theme.foreground }}>
                      Handle `osu://` Protocol Links
                    </span>
                    <Badge
                      variant={
                        protocolRegistered && protocolIsDefault
                          ? "default"
                          : protocolRegistered
                            ? "secondary"
                            : "outline"
                      }
                    >
                      {protocolRegistered
                        ? protocolIsDefault
                          ? "Active"
                          : "Registered"
                        : "Not Registered"}
                    </Badge>
                  </div>
                  <div
                    className="text-xs opacity-70 mt-0.5"
                    style={{ color: theme.mutedForeground }}
                  >
                    {protocolRegistered && !protocolIsDefault
                      ? "Dosuma is registered, but another app (like osu!) is currently set as the default osu:// handler in Windows."
                      : "Allows browser links and desktop deep links to automatically open and download in Dosuma."}
                  </div>
                </div>
                <div className="flex items-center gap-2 shrink-0">
                  {protocolRegistered && !protocolIsDefault && onOpenDefaultApps && (
                    <Button
                      size="sm"
                      variant="default"
                      onClick={onOpenDefaultApps}
                      className="h-8 text-xs shrink-0"
                    >
                      Default Apps
                    </Button>
                  )}
                  {onToggleProtocol && (
                    <Button
                      size="sm"
                      variant={protocolRegistered ? "outline" : "default"}
                      onClick={() => onToggleProtocol(!protocolRegistered)}
                      className="h-8 text-xs shrink-0"
                    >
                      {protocolRegistered ? "Unregister" : "Register Scheme"}
                    </Button>
                  )}
                </div>
              </div>
            </CardContent>
          </Card>

          {/* Optional Official osu! OAuth2 API */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">osu! API v2 OAuth (Optional)</CardTitle>
              <CardDescription>
                Provide OAuth client credentials for official metadata and personal favorites.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
              <div className="flex flex-col gap-1.5">
                <label className="text-xs font-medium" style={{ color: theme.foreground }}>
                  Client ID
                </label>
                <Input
                  value={settings.osuClientId || ""}
                  placeholder="e.g. 12345"
                  onChange={(e) => onUpdateSettings({ osuClientId: e.target.value })}
                  className="h-9 text-xs"
                />
              </div>

              <div className="flex flex-col gap-1.5">
                <label className="text-xs font-medium" style={{ color: theme.foreground }}>
                  Client Secret
                </label>
                <Input
                  type="password"
                  value={settings.osuClientSecret || ""}
                  placeholder="OAuth client secret from osu! profile"
                  onChange={(e) => onUpdateSettings({ osuClientSecret: e.target.value })}
                  className="h-9 text-xs font-mono"
                />
              </div>

              <div className="flex items-center justify-between pt-2">
                <Button
                  size="sm"
                  variant="outline"
                  disabled={testingOAuth || !settings.osuClientId}
                  onClick={handleTestOAuth}
                  className="h-8 text-xs"
                >
                  {testingOAuth ? "Testing Connection..." : "Test Connection"}
                </Button>

                {oauthResult && (
                  <span
                    className="text-xs font-medium"
                    style={{
                      color: oauthResult.includes("success") ? theme.primary : theme.destructive,
                    }}
                  >
                    {oauthResult}
                  </span>
                )}
              </div>
            </CardContent>
          </Card>
        </>
      )}

      {/* Tab: Appearance */}
      {activeTab === "appearance" && (
        <>
          <div className="flex flex-col gap-1">
            <h1 className="text-2xl font-bold tracking-tight m-0">Appearance</h1>
            <p className="text-sm m-0" style={{ color: theme.mutedForeground }}>
              Customize mode, color palettes, and typography.
            </p>
          </div>

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Mode</CardTitle>
              <CardDescription>Choose between light and dark appearance.</CardDescription>
            </CardHeader>
            <CardContent>
              <AppearancePicker
                value={settings.appearance}
                onChange={onAppearance}
                theme={theme}
                themeId={activeThemeId}
              />
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Themes & Typography</CardTitle>
              <CardDescription>Pick separate palettes for light and dark mode.</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
              <ThemePicker
                lightTheme={settings.lightTheme}
                darkTheme={settings.darkTheme}
                onLight={onLightTheme}
                onDark={onDarkTheme}
                theme={theme}
              />
              <Separator />
              <div className="flex items-center justify-between gap-4 pt-1">
                <span className="text-sm font-medium" style={{ color: theme.foreground }}>
                  Font family
                </span>
                <Dropdown
                  className="w-[220px]"
                  value={settings.font}
                  options={fonts.length > 0 ? fonts : [DEFAULT_FONT]}
                  render={(font) => (font === DEFAULT_FONT ? "System Default" : font)}
                  onChange={onFont}
                  theme={theme}
                  searchPlaceholder="Search fonts..."
                />
              </div>
            </CardContent>
          </Card>
        </>
      )}
    </div>
  );
}
