export namespace apperr {
	
	export class PublicError {
	    code: string;
	    message: string;
	    retryAfterSeconds?: number;
	
	    static createFrom(source: any = {}) {
	        return new PublicError(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	        this.retryAfterSeconds = source["retryAfterSeconds"];
	    }
	}

}

export namespace appinfo {
	
	export class Info {
	    name: string;
	    version: string;
	    goVersion: string;
	    platform: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.goVersion = source["goVersion"];
	        this.platform = source["platform"];
	    }
	}

}

export namespace images {
	
	export class Author {
	    name: string;
	    url: string;
	    credit: string;
	
	    static createFrom(source: any = {}) {
	        return new Author(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.credit = source["credit"];
	    }
	}
	export class License {
	    status: string;
	    name: string;
	    url: string;
	    notice: string;
	
	    static createFrom(source: any = {}) {
	        return new License(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.notice = source["notice"];
	    }
	}
	export class Image {
	    provider: string;
	    providerId: string;
	    pageUrl: string;
	    thumbnailUrl: string;
	    previewUrl: string;
	    downloadUrl: string;
	    width: number;
	    height: number;
	    mimeType: string;
	    fileSize: number;
	    author: Author;
	    sourceUrl: string;
	    license: License;
	
	    static createFrom(source: any = {}) {
	        return new Image(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.providerId = source["providerId"];
	        this.pageUrl = source["pageUrl"];
	        this.thumbnailUrl = source["thumbnailUrl"];
	        this.previewUrl = source["previewUrl"];
	        this.downloadUrl = source["downloadUrl"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.mimeType = source["mimeType"];
	        this.fileSize = source["fileSize"];
	        this.author = this.convertValues(source["author"], Author);
	        this.sourceUrl = source["sourceUrl"];
	        this.license = this.convertValues(source["license"], License);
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

export namespace main {
	
	export class About {
	    name: string;
	    version: string;
	    author: string;
	    authorUrl: string;
	    projectUrl: string;
	    issuesUrl: string;
	    license: string;
	    licenseUrl: string;
	    platform: string;
	    goVersion: string;
	    hasThirdPartyLicenses: boolean;
	
	    static createFrom(source: any = {}) {
	        return new About(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.author = source["author"];
	        this.authorUrl = source["authorUrl"];
	        this.projectUrl = source["projectUrl"];
	        this.issuesUrl = source["issuesUrl"];
	        this.license = source["license"];
	        this.licenseUrl = source["licenseUrl"];
	        this.platform = source["platform"];
	        this.goVersion = source["goVersion"];
	        this.hasThirdPartyLicenses = source["hasThirdPartyLicenses"];
	    }
	}
	export class AgentState {
	    running: boolean;
	    autostart: boolean;
	    outdated: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.autostart = source["autostart"];
	        this.outdated = source["outdated"];
	        this.error = source["error"];
	    }
	}
	export class CollectionInfo {
	    id: number;
	    name: string;
	    images: number;
	
	    static createFrom(source: any = {}) {
	        return new CollectionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.images = source["images"];
	    }
	}
	export class DatabaseStatus {
	    path: string;
	    schemaVersion: number;
	
	    static createFrom(source: any = {}) {
	        return new DatabaseStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.schemaVersion = source["schemaVersion"];
	    }
	}
	export class DownloadSettings {
	    size: string;
	    screenWidth: number;
	    screenHeight: number;
	
	    static createFrom(source: any = {}) {
	        return new DownloadSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.size = source["size"];
	        this.screenWidth = source["screenWidth"];
	        this.screenHeight = source["screenHeight"];
	    }
	}
	export class FetchedStats {
	    images: number;
	    bytes: number;
	    maxBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new FetchedStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.images = source["images"];
	        this.bytes = source["bytes"];
	        this.maxBytes = source["maxBytes"];
	    }
	}
	export class FolderInfo {
	    id: number;
	    path: string;
	    name: string;
	    images: number;
	    missing: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FolderInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.path = source["path"];
	        this.name = source["name"];
	        this.images = source["images"];
	        this.missing = source["missing"];
	    }
	}
	export class FolderSync {
	    folder: FolderInfo;
	    added: number;
	    updated: number;
	    removed: number;
	    skipped: number;
	
	    static createFrom(source: any = {}) {
	        return new FolderSync(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = this.convertValues(source["folder"], FolderInfo);
	        this.added = source["added"];
	        this.updated = source["updated"];
	        this.removed = source["removed"];
	        this.skipped = source["skipped"];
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
	export class LanguageState {
	    choice: string;
	    system: string;
	    active: string;
	    supported: string[];
	    messages: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new LanguageState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.choice = source["choice"];
	        this.system = source["system"];
	        this.active = source["active"];
	        this.supported = source["supported"];
	        this.messages = source["messages"];
	    }
	}
	export class LibraryItem {
	    id: number;
	    image: images.Image;
	    fileUrl: string;
	    addedAt: string;
	    hidden: boolean;
	    favorite: boolean;
	    stored: string;
	    originalWidth: number;
	    originalHeight: number;
	
	    static createFrom(source: any = {}) {
	        return new LibraryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.image = this.convertValues(source["image"], images.Image);
	        this.fileUrl = source["fileUrl"];
	        this.addedAt = source["addedAt"];
	        this.hidden = source["hidden"];
	        this.favorite = source["favorite"];
	        this.stored = source["stored"];
	        this.originalWidth = source["originalWidth"];
	        this.originalHeight = source["originalHeight"];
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
	export class LibraryPage {
	    items: LibraryItem[];
	    hasMore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LibraryPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], LibraryItem);
	        this.hasMore = source["hasMore"];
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
	export class LibraryStats {
	    images: number;
	    bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new LibraryStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.images = source["images"];
	        this.bytes = source["bytes"];
	    }
	}
	export class RotationSettings {
	    enabled: boolean;
	    interval: string;
	    collectionId: number;
	    savedSearchId: number;
	    folderId: number;
	    season: boolean;
	    order: string;
	
	    static createFrom(source: any = {}) {
	        return new RotationSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.interval = source["interval"];
	        this.collectionId = source["collectionId"];
	        this.savedSearchId = source["savedSearchId"];
	        this.folderId = source["folderId"];
	        this.season = source["season"];
	        this.order = source["order"];
	    }
	}
	export class WallpaperText {
	    credit: boolean;
	    creditCorner: string;
	    clock: boolean;
	    clockCorner: string;
	    clock12h: boolean;
	    clockDate: boolean;
	    clockSize: string;
	    textFile: boolean;
	    textFilePath: string;
	    textFileCorner: string;
	    textFileSize: string;
	    season: boolean;
	    seasonCorner: string;
	    seasonSize: string;
	    seasonKanji: boolean;
	    darken: string;
	    blur: string;
	    tone: string;
	    vignette: boolean;
	    style: string;
	    styleSize: string;
	    styleMix: number;
	
	    static createFrom(source: any = {}) {
	        return new WallpaperText(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.credit = source["credit"];
	        this.creditCorner = source["creditCorner"];
	        this.clock = source["clock"];
	        this.clockCorner = source["clockCorner"];
	        this.clock12h = source["clock12h"];
	        this.clockDate = source["clockDate"];
	        this.clockSize = source["clockSize"];
	        this.textFile = source["textFile"];
	        this.textFilePath = source["textFilePath"];
	        this.textFileCorner = source["textFileCorner"];
	        this.textFileSize = source["textFileSize"];
	        this.season = source["season"];
	        this.seasonCorner = source["seasonCorner"];
	        this.seasonSize = source["seasonSize"];
	        this.seasonKanji = source["seasonKanji"];
	        this.darken = source["darken"];
	        this.blur = source["blur"];
	        this.tone = source["tone"];
	        this.vignette = source["vignette"];
	        this.style = source["style"];
	        this.styleSize = source["styleSize"];
	        this.styleMix = source["styleMix"];
	    }
	}
	export class RotationState {
	    settings: RotationSettings;
	    intervals: string[];
	    agent: AgentState;
	    showInTray: boolean;
	    trayHost: boolean;
	    nextChange: string;
	    lastImageId: number;
	    currentFavorite: boolean;
	    lastChange: string;
	    varietyRunning: boolean;
	    sourceImages: number;
	    text: WallpaperText;
	
	    static createFrom(source: any = {}) {
	        return new RotationState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.settings = this.convertValues(source["settings"], RotationSettings);
	        this.intervals = source["intervals"];
	        this.agent = this.convertValues(source["agent"], AgentState);
	        this.showInTray = source["showInTray"];
	        this.trayHost = source["trayHost"];
	        this.nextChange = source["nextChange"];
	        this.lastImageId = source["lastImageId"];
	        this.currentFavorite = source["currentFavorite"];
	        this.lastChange = source["lastChange"];
	        this.varietyRunning = source["varietyRunning"];
	        this.sourceImages = source["sourceImages"];
	        this.text = this.convertValues(source["text"], WallpaperText);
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
	export class SavedSearch {
	    id: number;
	    name: string;
	    query: searches.Query;
	
	    static createFrom(source: any = {}) {
	        return new SavedSearch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.query = this.convertValues(source["query"], searches.Query);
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
	export class SourceStatus {
	    providerId: string;
	    name: string;
	    page: number;
	    hasMore: boolean;
	    count: number;
	    error?: apperr.PublicError;
	
	    static createFrom(source: any = {}) {
	        return new SourceStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.providerId = source["providerId"];
	        this.name = source["name"];
	        this.page = source["page"];
	        this.hasMore = source["hasMore"];
	        this.count = source["count"];
	        this.error = this.convertValues(source["error"], apperr.PublicError);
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
	export class SearchResult {
	    images: images.Image[];
	    sources: SourceStatus[];
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.images = this.convertValues(source["images"], images.Image);
	        this.sources = this.convertValues(source["sources"], SourceStatus);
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
	export class SeasonInfo {
	    kanji: string;
	    romaji: string;
	    name: string;
	    from: string;
	    until: string;
	    search: string;
	    nextKanji: string;
	    nextName: string;
	    nextFrom: string;
	    index: number;
	    seasonsLen: number;
	
	    static createFrom(source: any = {}) {
	        return new SeasonInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kanji = source["kanji"];
	        this.romaji = source["romaji"];
	        this.name = source["name"];
	        this.from = source["from"];
	        this.until = source["until"];
	        this.search = source["search"];
	        this.nextKanji = source["nextKanji"];
	        this.nextName = source["nextName"];
	        this.nextFrom = source["nextFrom"];
	        this.index = source["index"];
	        this.seasonsLen = source["seasonsLen"];
	    }
	}
	
	export class Status {
	    app: appinfo.Info;
	    database: DatabaseStatus;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app = this.convertValues(source["app"], appinfo.Info);
	        this.database = this.convertValues(source["database"], DatabaseStatus);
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
	export class UpdateState {
	    enabled: boolean;
	    available: string;
	    url: string;
	    checkedAt: string;
	    viaSystem: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.available = source["available"];
	        this.url = source["url"];
	        this.checkedAt = source["checkedAt"];
	        this.viaSystem = source["viaSystem"];
	    }
	}
	export class WallpaperResult {
	    method: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new WallpaperResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.method = source["method"];
	        this.message = source["message"];
	    }
	}

}

export namespace providers {
	
	export class Query {
	    text: string;
	    exclude: string[];
	    page: number;
	    minWidth: number;
	    minHeight: number;
	    orientation: string;
	    categories: string[];
	    hiddenTags: string[];
	
	    static createFrom(source: any = {}) {
	        return new Query(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.exclude = source["exclude"];
	        this.page = source["page"];
	        this.minWidth = source["minWidth"];
	        this.minHeight = source["minHeight"];
	        this.orientation = source["orientation"];
	        this.categories = source["categories"];
	        this.hiddenTags = source["hiddenTags"];
	    }
	}

}

export namespace search {
	
	export class ProviderInfo {
	    id: string;
	    name: string;
	    contentWarning?: string;
	    enabledByDefault: boolean;
	    categories: boolean;
	    tags: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProviderInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.contentWarning = source["contentWarning"];
	        this.enabledByDefault = source["enabledByDefault"];
	        this.categories = source["categories"];
	        this.tags = source["tags"];
	    }
	}
	export class SourcePage {
	    providerId: string;
	    page: number;
	
	    static createFrom(source: any = {}) {
	        return new SourcePage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.providerId = source["providerId"];
	        this.page = source["page"];
	    }
	}

}

export namespace searches {
	
	export class Query {
	    text: string;
	    providerIds: string[];
	    minWidth: number;
	    minHeight: number;
	    orientation: string;
	    categories: string[];
	
	    static createFrom(source: any = {}) {
	        return new Query(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.providerIds = source["providerIds"];
	        this.minWidth = source["minWidth"];
	        this.minHeight = source["minHeight"];
	        this.orientation = source["orientation"];
	        this.categories = source["categories"];
	    }
	}

}

export namespace settings {
	
	export class SearchFilters {
	    providerIds: string[];
	    minWidth: number;
	    minHeight: number;
	    orientation: string;
	    categories: string[];
	
	    static createFrom(source: any = {}) {
	        return new SearchFilters(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.providerIds = source["providerIds"];
	        this.minWidth = source["minWidth"];
	        this.minHeight = source["minHeight"];
	        this.orientation = source["orientation"];
	        this.categories = source["categories"];
	    }
	}

}

