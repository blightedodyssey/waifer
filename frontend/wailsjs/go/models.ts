export namespace browsers {
	
	export class ProfileInfo {
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}
	export class BrowserInfo {
	    name: string;
	    display: string;
	    profiles: ProfileInfo[];
	    hasData: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BrowserInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.display = source["display"];
	        this.profiles = this.convertValues(source["profiles"], ProfileInfo);
	        this.hasData = source["hasData"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DetectedBrowsers {
	    browsers: BrowserInfo[];
	    extensionPath: string;
	    hasExtension: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DetectedBrowsers(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.browsers = this.convertValues(source["browsers"], BrowserInfo);
	        this.extensionPath = source["extensionPath"];
	        this.hasExtension = source["hasExtension"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace bundle {
	
	export class Result {
	    dir: string;
	    colors_toml: string;
	    wallpaper?: string;
	    custom_css?: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.colors_toml = source["colors_toml"];
	        this.wallpaper = source["wallpaper"];
	        this.custom_css = source["custom_css"];
	    }
	}

}

export namespace color {
	
	export class Adjustments {
	    vibrance: number;
	    saturation: number;
	    contrast: number;
	    brightness: number;
	    shadows: number;
	    highlights: number;
	    hueShift: number;
	    temperature: number;
	    tint: number;
	    gamma: number;
	    blackPoint: number;
	    whitePoint: number;
	
	    static createFrom(source: any = {}) {
	        return new Adjustments(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.vibrance = source["vibrance"];
	        this.saturation = source["saturation"];
	        this.contrast = source["contrast"];
	        this.brightness = source["brightness"];
	        this.shadows = source["shadows"];
	        this.highlights = source["highlights"];
	        this.hueShift = source["hueShift"];
	        this.temperature = source["temperature"];
	        this.tint = source["tint"];
	        this.gamma = source["gamma"];
	        this.blackPoint = source["blackPoint"];
	        this.whitePoint = source["whitePoint"];
	    }
	}

}

export namespace copilot {
	
	export class KeyStatus {
	    provider: string;
	    baseURL?: string;
	    model?: string;
	    hasKey: boolean;
	    keyHint?: string;
	
	    static createFrom(source: any = {}) {
	        return new KeyStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.baseURL = source["baseURL"];
	        this.model = source["model"];
	        this.hasKey = source["hasKey"];
	        this.keyHint = source["keyHint"];
	    }
	}
	export class BYOKStatus {
	    cloudLLM: KeyStatus;
	    pixelArt: KeyStatus;
	
	    static createFrom(source: any = {}) {
	        return new BYOKStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cloudLLM = this.convertValues(source["cloudLLM"], KeyStatus);
	        this.pixelArt = this.convertValues(source["pixelArt"], KeyStatus);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BYOKUpdate {
	    target: string;
	    provider: string;
	    baseURL?: string;
	    model?: string;
	    key?: string;
	
	    static createFrom(source: any = {}) {
	        return new BYOKUpdate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.target = source["target"];
	        this.provider = source["provider"];
	        this.baseURL = source["baseURL"];
	        this.model = source["model"];
	        this.key = source["key"];
	    }
	}
	
	export class Palette {
	    palette: string[];
	    extendedColors: Record<string, string>;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Palette(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.palette = source["palette"];
	        this.extendedColors = source["extendedColors"];
	        this.name = source["name"];
	    }
	}
	export class RuntimeStatus {
	    available: boolean;
	    modelInstalled: boolean;
	    runtimeInstalled: boolean;
	    downloadSizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new RuntimeStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.modelInstalled = source["modelInstalled"];
	        this.runtimeInstalled = source["runtimeInstalled"];
	        this.downloadSizeBytes = source["downloadSizeBytes"];
	    }
	}

}

export namespace favorites {
	
	export class Favorite {
	    path: string;
	    type?: string;
	    data?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Favorite(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.type = source["type"];
	        this.data = source["data"];
	    }
	}

}

export namespace githubsource {
	
	export class ImageInfo {
	    name: string;
	    url: string;
	    size: number;
	    type: string;
	    path: string;
	    htmlURL: string;
	
	    static createFrom(source: any = {}) {
	        return new ImageInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.size = source["size"];
	        this.type = source["type"];
	        this.path = source["path"];
	        this.htmlURL = source["htmlURL"];
	    }
	}
	export class ListContentsResult {
	    items: ImageInfo[];
	
	    static createFrom(source: any = {}) {
	        return new ListContentsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], ImageInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ThumbnailResult {
	    dataURL: string;
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new ThumbnailResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dataURL = source["dataURL"];
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}

}

export namespace harnesses {
	
	export class HarnessInfo {
	    name: string;
	    display: string;
	    path: string;
	    hasData: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HarnessInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.display = source["display"];
	        this.path = source["path"];
	        this.hasData = source["hasData"];
	    }
	}
	export class DetectedHarnesses {
	    harnesses: HarnessInfo[];
	
	    static createFrom(source: any = {}) {
	        return new DetectedHarnesses(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.harnesses = this.convertValues(source["harnesses"], HarnessInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace icontheme {
	
	export class PreviewSample {
	    kind: string;
	    pngData: string;
	
	    static createFrom(source: any = {}) {
	        return new PreviewSample(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.pngData = source["pngData"];
	    }
	}
	export class Selection {
	    mode: string;
	    id?: string;
	
	    static createFrom(source: any = {}) {
	        return new Selection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.id = source["id"];
	    }
	}
	export class ThemePreview {
	    themeId: string;
	    samples: PreviewSample[];
	
	    static createFrom(source: any = {}) {
	        return new ThemePreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.themeId = source["themeId"];
	        this.samples = this.convertValues(source["samples"], PreviewSample);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ThemeSummary {
	    id: string;
	    name: string;
	    inherits?: string[];
	    origin: string;
	    hasPreview: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ThemeSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.inherits = source["inherits"];
	        this.origin = source["origin"];
	        this.hasPreview = source["hasPreview"];
	    }
	}

}

export namespace ipc {
	
	export class Request {
	    cmd: string;
	    path?: string;
	    mode?: string;
	    name?: string;
	    index?: number;
	    value?: string;
	    palette?: string[];
	    vibrance?: number;
	    saturation?: number;
	    contrast?: number;
	    brightness?: number;
	    shadows?: number;
	    highlights?: number;
	    hue_shift?: number;
	    temperature?: number;
	    tint?: number;
	    gamma?: number;
	    black_point?: number;
	    white_point?: number;
	    light_mode?: boolean;
	    enabled?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Request(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cmd = source["cmd"];
	        this.path = source["path"];
	        this.mode = source["mode"];
	        this.name = source["name"];
	        this.index = source["index"];
	        this.value = source["value"];
	        this.palette = source["palette"];
	        this.vibrance = source["vibrance"];
	        this.saturation = source["saturation"];
	        this.contrast = source["contrast"];
	        this.brightness = source["brightness"];
	        this.shadows = source["shadows"];
	        this.highlights = source["highlights"];
	        this.hue_shift = source["hue_shift"];
	        this.temperature = source["temperature"];
	        this.tint = source["tint"];
	        this.gamma = source["gamma"];
	        this.black_point = source["black_point"];
	        this.white_point = source["white_point"];
	        this.light_mode = source["light_mode"];
	        this.enabled = source["enabled"];
	    }
	}
	export class Response {
	    ok: boolean;
	    error?: string;
	    palette?: string[];
	    light_mode?: boolean;
	    mode?: string;
	    wallpaper?: string;
	    data?: number[];
	
	    static createFrom(source: any = {}) {
	        return new Response(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.palette = source["palette"];
	        this.light_mode = source["light_mode"];
	        this.mode = source["mode"];
	        this.wallpaper = source["wallpaper"];
	        this.data = source["data"];
	    }
	}

}

export namespace main {
	
	export class AetherDirStatus {
	    currentThemePath: string;
	    hasCurrentTheme: boolean;
	    templateCount: number;
	    hasHookScript: boolean;
	    templatesDir: string;
	    hooksDir: string;
	
	    static createFrom(source: any = {}) {
	        return new AetherDirStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentThemePath = source["currentThemePath"];
	        this.hasCurrentTheme = source["hasCurrentTheme"];
	        this.templateCount = source["templateCount"];
	        this.hasHookScript = source["hasHookScript"];
	        this.templatesDir = source["templatesDir"];
	        this.hooksDir = source["hooksDir"];
	    }
	}
	export class ApplyThemeRequest {
	    palette: string[];
	    wallpaperPath: string;
	    wallpaperBlur: boolean;
	    lightMode: boolean;
	    additionalImages: string[];
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    settings: theme.Settings;
	    appOverrides: Record<string, any>;
	    iconTheme: icontheme.Selection;
	
	    static createFrom(source: any = {}) {
	        return new ApplyThemeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.palette = source["palette"];
	        this.wallpaperPath = source["wallpaperPath"];
	        this.wallpaperBlur = source["wallpaperBlur"];
	        this.lightMode = source["lightMode"];
	        this.additionalImages = source["additionalImages"];
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.settings = this.convertValues(source["settings"], theme.Settings);
	        this.appOverrides = source["appOverrides"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExportFavoritesRequest {
	    paths: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExportFavoritesRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.paths = source["paths"];
	    }
	}
	export class ExportThemeRequest {
	    name: string;
	    includedApps: string[];
	    palette: string[];
	    wallpaperPath: string;
	    wallpaperBlur: boolean;
	    lightMode: boolean;
	    additionalImages: string[];
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    installToOmarchy: boolean;
	    appOverrides: Record<string, any>;
	    iconTheme: icontheme.Selection;
	
	    static createFrom(source: any = {}) {
	        return new ExportThemeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.includedApps = source["includedApps"];
	        this.palette = source["palette"];
	        this.wallpaperPath = source["wallpaperPath"];
	        this.wallpaperBlur = source["wallpaperBlur"];
	        this.lightMode = source["lightMode"];
	        this.additionalImages = source["additionalImages"];
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.installToOmarchy = source["installToOmarchy"];
	        this.appOverrides = source["appOverrides"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExternalImportPreview {
	    has_external_theme: boolean;
	    has_colors: boolean;
	    has_wallpaper: boolean;
	    source_url: string;
	    palette?: string[];
	    wallpaper?: string;
	    theme_name?: string;
	    mode?: string;
	    edit: boolean;
	    omarchy_theme_name?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExternalImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.has_external_theme = source["has_external_theme"];
	        this.has_colors = source["has_colors"];
	        this.has_wallpaper = source["has_wallpaper"];
	        this.source_url = source["source_url"];
	        this.palette = source["palette"];
	        this.wallpaper = source["wallpaper"];
	        this.theme_name = source["theme_name"];
	        this.mode = source["mode"];
	        this.edit = source["edit"];
	        this.omarchy_theme_name = source["omarchy_theme_name"];
	    }
	}
	export class ExtractFromImagesResult {
	    palette: string[];
	    skipped: number;
	
	    static createFrom(source: any = {}) {
	        return new ExtractFromImagesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.palette = source["palette"];
	        this.skipped = source["skipped"];
	    }
	}
	export class ImportResult {
	    colors: string[];
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    name: string;
	    path: string;
	    wallpaperPath: string;
	    wallpaperBlur: boolean;
	    lightMode: boolean;
	    iconTheme: icontheme.Selection;
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.colors = source["colors"];
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.wallpaperPath = source["wallpaperPath"];
	        this.wallpaperBlur = source["wallpaperBlur"];
	        this.lightMode = source["lightMode"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SaveAndApplyThemeRequest {
	    name: string;
	    updateExisting: boolean;
	    palette: string[];
	    wallpaperPath: string;
	    wallpaperBlur: boolean;
	    lightMode: boolean;
	    additionalImages: string[];
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    settings: theme.Settings;
	    appOverrides: Record<string, any>;
	    iconTheme: icontheme.Selection;
	
	    static createFrom(source: any = {}) {
	        return new SaveAndApplyThemeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.updateExisting = source["updateExisting"];
	        this.palette = source["palette"];
	        this.wallpaperPath = source["wallpaperPath"];
	        this.wallpaperBlur = source["wallpaperBlur"];
	        this.lightMode = source["lightMode"];
	        this.additionalImages = source["additionalImages"];
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.settings = this.convertValues(source["settings"], theme.Settings);
	        this.appOverrides = source["appOverrides"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SaveBlueprintRequest {
	    name: string;
	    palette: string[];
	    wallpaperPath: string;
	    wallpaperBlur: boolean;
	    lightMode: boolean;
	    additionalImages: string[];
	    lockedColors: number[];
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    appOverrides: Record<string, any>;
	    adjustments: Record<string, number>;
	    iconTheme: icontheme.Selection;
	
	    static createFrom(source: any = {}) {
	        return new SaveBlueprintRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.palette = source["palette"];
	        this.wallpaperPath = source["wallpaperPath"];
	        this.wallpaperBlur = source["wallpaperBlur"];
	        this.lightMode = source["lightMode"];
	        this.additionalImages = source["additionalImages"];
	        this.lockedColors = source["lockedColors"];
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.appOverrides = source["appOverrides"];
	        this.adjustments = source["adjustments"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SyncStateRequest {
	    palette: string[];
	    wallpaperPath: string;
	    wallpaperBlur: boolean;
	    lightMode: boolean;
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    appOverrides: Record<string, any>;
	    additionalImages: string[];
	    iconTheme: icontheme.Selection;
	
	    static createFrom(source: any = {}) {
	        return new SyncStateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.palette = source["palette"];
	        this.wallpaperPath = source["wallpaperPath"];
	        this.wallpaperBlur = source["wallpaperBlur"];
	        this.lightMode = source["lightMode"];
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.appOverrides = source["appOverrides"];
	        this.additionalImages = source["additionalImages"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WebUIPackageRequest {
	    name: string;
	    url: string;
	    command: string;
	    args?: string[];
	    workDir: string;
	    iconPath: string;
	    desktopShortcut: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WebUIPackageRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.command = source["command"];
	        this.args = source["args"];
	        this.workDir = source["workDir"];
	        this.iconPath = source["iconPath"];
	        this.desktopShortcut = source["desktopShortcut"];
	    }
	}

}

export namespace omarchy {
	
	export class Capabilities {
	    available: boolean;
	    version: string;
	    themesDir: string;
	    stateDir: string;
	    currentTheme: string;
	    overrideApps: string[];
	
	    static createFrom(source: any = {}) {
	        return new Capabilities(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.version = source["version"];
	        this.themesDir = source["themesDir"];
	        this.stateDir = source["stateDir"];
	        this.currentTheme = source["currentTheme"];
	        this.overrideApps = source["overrideApps"];
	    }
	}
	export class Theme {
	    name: string;
	    path: string;
	    sources: string[];
	    colors: string[];
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    iconTheme: icontheme.Selection;
	    background: string;
	    foreground: string;
	    mode: string;
	    preview: string;
	    wallpapers: string[];
	    isSymlink: boolean;
	    isOverlay: boolean;
	    isUserTheme: boolean;
	    canApply: boolean;
	    isCurrentTheme: boolean;
	    isAetherGenerated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Theme(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.sources = source["sources"];
	        this.colors = source["colors"];
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	        this.background = source["background"];
	        this.foreground = source["foreground"];
	        this.mode = source["mode"];
	        this.preview = source["preview"];
	        this.wallpapers = source["wallpapers"];
	        this.isSymlink = source["isSymlink"];
	        this.isOverlay = source["isOverlay"];
	        this.isUserTheme = source["isUserTheme"];
	        this.canApply = source["canApply"];
	        this.isCurrentTheme = source["isCurrentTheme"];
	        this.isAetherGenerated = source["isAetherGenerated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace repackager {
	
	export class App {
	    name: string;
	    url: string;
	    command: string;
	    args?: string[];
	    workDir: string;
	    iconPath: string;
	    desktopShortcut: boolean;
	    slug: string;
	    exePath?: string;
	
	    static createFrom(source: any = {}) {
	        return new App(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.command = source["command"];
	        this.args = source["args"];
	        this.workDir = source["workDir"];
	        this.iconPath = source["iconPath"];
	        this.desktopShortcut = source["desktopShortcut"];
	        this.slug = source["slug"];
	        this.exePath = source["exePath"];
	    }
	}

}

export namespace scheduler {
	
	export class Settings {
	    enabled: boolean;
	    light_blueprint: string;
	    dark_blueprint: string;
	    mode: string;
	    latitude?: number;
	    longitude?: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.light_blueprint = source["light_blueprint"];
	        this.dark_blueprint = source["dark_blueprint"];
	        this.mode = source["mode"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	    }
	}

}

export namespace snapshot {
	
	export class Info {
	    id: string;
	    label: string;
	    created_at: time.Time;
	    files: string[];
	    windhawk_mods?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.created_at = this.convertValues(source["created_at"], time.Time);
	        this.files = source["files"];
	        this.windhawk_mods = source["windhawk_mods"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace sources {
	
	export class Item {
	    id?: string;
	    title: string;
	    url?: string;
	    thumb?: string;
	    colors?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.thumb = source["thumb"];
	        this.colors = source["colors"];
	    }
	}
	export class Status {
	    id: string;
	    name: string;
	    description: string;
	    hosts: string[];
	    local: boolean;
	    enabled: boolean;
	    lastSync?: number;
	    detail?: string;
	    error?: string;
	    items?: Item[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.hosts = source["hosts"];
	        this.local = source["local"];
	        this.enabled = source["enabled"];
	        this.lastSync = source["lastSync"];
	        this.detail = source["detail"];
	        this.error = source["error"];
	        this.items = this.convertValues(source["items"], Item);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace template {
	
	export class ColorRoles {
	    background: string;
	    foreground: string;
	    black: string;
	    red: string;
	    green: string;
	    yellow: string;
	    blue: string;
	    magenta: string;
	    cyan: string;
	    white: string;
	    bright_black: string;
	    bright_red: string;
	    bright_green: string;
	    bright_yellow: string;
	    bright_blue: string;
	    bright_magenta: string;
	    bright_cyan: string;
	    bright_white: string;
	    accent: string;
	    cursor: string;
	    selection_foreground: string;
	    selection_background: string;
	
	    static createFrom(source: any = {}) {
	        return new ColorRoles(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.background = source["background"];
	        this.foreground = source["foreground"];
	        this.black = source["black"];
	        this.red = source["red"];
	        this.green = source["green"];
	        this.yellow = source["yellow"];
	        this.blue = source["blue"];
	        this.magenta = source["magenta"];
	        this.cyan = source["cyan"];
	        this.white = source["white"];
	        this.bright_black = source["bright_black"];
	        this.bright_red = source["bright_red"];
	        this.bright_green = source["bright_green"];
	        this.bright_yellow = source["bright_yellow"];
	        this.bright_blue = source["bright_blue"];
	        this.bright_magenta = source["bright_magenta"];
	        this.bright_cyan = source["bright_cyan"];
	        this.bright_white = source["bright_white"];
	        this.accent = source["accent"];
	        this.cursor = source["cursor"];
	        this.selection_foreground = source["selection_foreground"];
	        this.selection_background = source["selection_background"];
	    }
	}

}

export namespace theme {
	
	export class ApplyTimings {
	    extract_ms: number;
	    render_ms: number;
	    windows_native_ms: number;
	    targets_ms: number;
	    total_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new ApplyTimings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.extract_ms = source["extract_ms"];
	        this.render_ms = source["render_ms"];
	        this.windows_native_ms = source["windows_native_ms"];
	        this.targets_ms = source["targets_ms"];
	        this.total_ms = source["total_ms"];
	    }
	}
	export class ApplyResult {
	    success: boolean;
	    isOmarchy: boolean;
	    themePath: string;
	    applied?: string[];
	    warnings?: string[];
	    error?: string;
	    timings: ApplyTimings;
	
	    static createFrom(source: any = {}) {
	        return new ApplyResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.isOmarchy = source["isOmarchy"];
	        this.themePath = source["themePath"];
	        this.applied = source["applied"];
	        this.warnings = source["warnings"];
	        this.error = source["error"];
	        this.timings = this.convertValues(source["timings"], ApplyTimings);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Settings {
	    includeZed: boolean;
	    includeVscode: boolean;
	    includeNeovim: boolean;
	    selectedNeovimConfig: string;
	    includedApps?: Record<string, boolean>;
	    excludedApps?: Record<string, boolean>;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.includeZed = source["includeZed"];
	        this.includeVscode = source["includeVscode"];
	        this.includeNeovim = source["includeNeovim"];
	        this.selectedNeovimConfig = source["selectedNeovimConfig"];
	        this.includedApps = source["includedApps"];
	        this.excludedApps = source["excludedApps"];
	    }
	}
	export class StateSnapshot {
	    palette: string[];
	    wallpaperPath: string;
	    wallpaperBlur: boolean;
	    lightMode: boolean;
	    lockedColors: Record<number, boolean>;
	    colorRoles: template.ColorRoles;
	    extendedColors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    extractionMode: string;
	    additionalImages: string[];
	    appOverrides: Record<string, any>;
	    iconTheme: icontheme.Selection;
	
	    static createFrom(source: any = {}) {
	        return new StateSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.palette = source["palette"];
	        this.wallpaperPath = source["wallpaperPath"];
	        this.wallpaperBlur = source["wallpaperBlur"];
	        this.lightMode = source["lightMode"];
	        this.lockedColors = source["lockedColors"];
	        this.colorRoles = this.convertValues(source["colorRoles"], template.ColorRoles);
	        this.extendedColors = source["extendedColors"];
	        this.nativeColors = source["nativeColors"];
	        this.extractionMode = source["extractionMode"];
	        this.additionalImages = source["additionalImages"];
	        this.appOverrides = source["appOverrides"];
	        this.iconTheme = this.convertValues(source["iconTheme"], icontheme.Selection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace time {
	
	export class Time {
	
	
	    static createFrom(source: any = {}) {
	        return new Time(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}

}

export namespace wallhaven {
	
	export class SearchMeta {
	    current_page: number;
	    last_page: number;
	    total: number;
	    seed?: string;
	
	    static createFrom(source: any = {}) {
	        return new SearchMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current_page = source["current_page"];
	        this.last_page = source["last_page"];
	        this.total = source["total"];
	        this.seed = source["seed"];
	    }
	}
	export class SearchParams {
	    q: string;
	    categories: string;
	    purity: string;
	    sorting: string;
	    order: string;
	    page: number;
	    atleast: string;
	    colors: string;
	
	    static createFrom(source: any = {}) {
	        return new SearchParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.q = source["q"];
	        this.categories = source["categories"];
	        this.purity = source["purity"];
	        this.sorting = source["sorting"];
	        this.order = source["order"];
	        this.page = source["page"];
	        this.atleast = source["atleast"];
	        this.colors = source["colors"];
	    }
	}
	export class WallpaperInfo {
	    id: string;
	    url: string;
	    path: string;
	    resolution: string;
	    file_size: number;
	    category: string;
	    purity: string;
	    thumbs: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new WallpaperInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.url = source["url"];
	        this.path = source["path"];
	        this.resolution = source["resolution"];
	        this.file_size = source["file_size"];
	        this.category = source["category"];
	        this.purity = source["purity"];
	        this.thumbs = source["thumbs"];
	    }
	}
	export class SearchResult {
	    data: WallpaperInfo[];
	    meta: SearchMeta;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], WallpaperInfo);
	        this.meta = this.convertValues(source["meta"], SearchMeta);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace wallpaper {
	
	export class WallpaperInfo {
	    path: string;
	    name: string;
	    size: number;
	    modTime: number;
	
	    static createFrom(source: any = {}) {
	        return new WallpaperInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	    }
	}

}

export namespace winsys {
	
	export class TargetInfo {
	    id: string;
	    name: string;
	    category: string;
	    installed: boolean;
	    mode: string;
	    supported: boolean;
	    via?: string;
	    configPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new TargetInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.installed = source["installed"];
	        this.mode = source["mode"];
	        this.supported = source["supported"];
	        this.via = source["via"];
	        this.configPath = source["configPath"];
	    }
	}

}

