export namespace main {
	
	export class AppInfo {
	    version: string;
	    host: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.host = source["host"];
	    }
	}
	export class AuthView {
	    state: string;
	    message: string;
	    remembered: boolean;
	    account: string;
	    sessionOpen: boolean;
	    logins: number;
	    unreleased: number;
	    recoveries: number;
	
	    static createFrom(source: any = {}) {
	        return new AuthView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.message = source["message"];
	        this.remembered = source["remembered"];
	        this.account = source["account"];
	        this.sessionOpen = source["sessionOpen"];
	        this.logins = source["logins"];
	        this.unreleased = source["unreleased"];
	        this.recoveries = source["recoveries"];
	    }
	}
	export class BandView {
	    name: string;
	    band: string;
	    ssid: string;
	    bssid: string;
	    up: boolean;
	    clients: number;
	    max: number;
	    security: string;
	
	    static createFrom(source: any = {}) {
	        return new BandView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.band = source["band"];
	        this.ssid = source["ssid"];
	        this.bssid = source["bssid"];
	        this.up = source["up"];
	        this.clients = source["clients"];
	        this.max = source["max"];
	        this.security = source["security"];
	    }
	}
	export class DMZView {
	    destination: string;
	    deviceName: string;
	    enabled: boolean;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DMZView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.destination = source["destination"];
	        this.deviceName = source["deviceName"];
	        this.enabled = source["enabled"];
	        this.active = source["active"];
	    }
	}
	export class DeviceSummary {
	    total: number;
	    active: number;
	    wireless: number;
	    wired: number;
	    viaExtender: number;
	
	    static createFrom(source: any = {}) {
	        return new DeviceSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.active = source["active"];
	        this.wireless = source["wireless"];
	        this.wired = source["wired"];
	        this.viaExtender = source["viaExtender"];
	    }
	}
	export class DeviceView {
	    mac: string;
	    name: string;
	    type: string;
	    vendor: string;
	    active: boolean;
	    medium: string;
	    via: string;
	    viaName: string;
	    port: string;
	    band: string;
	    standard: string;
	    signal: number;
	    downKbps: number;
	    upKbps: number;
	    ipv4: string;
	    ipv4From: string;
	    ipv6: string[];
	    reserved: boolean;
	    firstSeen: string;
	    lastSeen: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mac = source["mac"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.vendor = source["vendor"];
	        this.active = source["active"];
	        this.medium = source["medium"];
	        this.via = source["via"];
	        this.viaName = source["viaName"];
	        this.port = source["port"];
	        this.band = source["band"];
	        this.standard = source["standard"];
	        this.signal = source["signal"];
	        this.downKbps = source["downKbps"];
	        this.upKbps = source["upKbps"];
	        this.ipv4 = source["ipv4"];
	        this.ipv4From = source["ipv4From"];
	        this.ipv6 = source["ipv6"];
	        this.reserved = source["reserved"];
	        this.firstSeen = source["firstSeen"];
	        this.lastSeen = source["lastSeen"];
	    }
	}
	export class RadioView {
	    band: string;
	    up: boolean;
	    channel: number;
	    autoChannel: boolean;
	    width: string;
	    widthSetting: string;
	    standards: string;
	    wifiGen: string;
	    noise: number;
	    channelLoad: number;
	    interference: number;
	    channelsInUse: string;
	
	    static createFrom(source: any = {}) {
	        return new RadioView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.band = source["band"];
	        this.up = source["up"];
	        this.channel = source["channel"];
	        this.autoChannel = source["autoChannel"];
	        this.width = source["width"];
	        this.widthSetting = source["widthSetting"];
	        this.standards = source["standards"];
	        this.wifiGen = source["wifiGen"];
	        this.noise = source["noise"];
	        this.channelLoad = source["channelLoad"];
	        this.interference = source["interference"];
	        this.channelsInUse = source["channelsInUse"];
	    }
	}
	export class ExtenderDetailView {
	    mac: string;
	    name: string;
	    model: string;
	    firmware: string;
	    serial: string;
	    ip: string;
	    uptime: number;
	    memoryUsed: number;
	    memoryTotal: number;
	    led: number;
	    ledColor: string;
	    clients: number;
	    networks: BandView[];
	    radios: RadioView[];
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExtenderDetailView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mac = source["mac"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.firmware = source["firmware"];
	        this.serial = source["serial"];
	        this.ip = source["ip"];
	        this.uptime = source["uptime"];
	        this.memoryUsed = source["memoryUsed"];
	        this.memoryTotal = source["memoryTotal"];
	        this.led = source["led"];
	        this.ledColor = source["ledColor"];
	        this.clients = source["clients"];
	        this.networks = this.convertValues(source["networks"], BandView);
	        this.radios = this.convertValues(source["radios"], RadioView);
	        this.errors = source["errors"];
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
	export class ExtenderView {
	    mac: string;
	    name: string;
	    model: string;
	    vendor: string;
	    serial: string;
	    firmware: string;
	    ip: string;
	    online: boolean;
	    state: string;
	    uplink: string;
	    interface: string;
	    bands: string;
	    pairedSince: string;
	    lastCheck: string;
	
	    static createFrom(source: any = {}) {
	        return new ExtenderView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mac = source["mac"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.vendor = source["vendor"];
	        this.serial = source["serial"];
	        this.firmware = source["firmware"];
	        this.ip = source["ip"];
	        this.online = source["online"];
	        this.state = source["state"];
	        this.uplink = source["uplink"];
	        this.interface = source["interface"];
	        this.bands = source["bands"];
	        this.pairedSince = source["pairedSince"];
	        this.lastCheck = source["lastCheck"];
	    }
	}
	export class GatewayView {
	    name: string;
	    vendor: string;
	    productClass: string;
	    serial: string;
	    firmware: string;
	    mac: string;
	
	    static createFrom(source: any = {}) {
	        return new GatewayView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.vendor = source["vendor"];
	        this.productClass = source["productClass"];
	        this.serial = source["serial"];
	        this.firmware = source["firmware"];
	        this.mac = source["mac"];
	    }
	}
	export class StaticLeaseView {
	    mac: string;
	    ip: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new StaticLeaseView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mac = source["mac"];
	        this.ip = source["ip"];
	        this.name = source["name"];
	    }
	}
	export class LeaseView {
	    mac: string;
	    ip: string;
	    name: string;
	    pool: string;
	    active: boolean;
	    reserved: boolean;
	    remaining: number;
	    leaseTime: number;
	
	    static createFrom(source: any = {}) {
	        return new LeaseView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mac = source["mac"];
	        this.ip = source["ip"];
	        this.name = source["name"];
	        this.pool = source["pool"];
	        this.active = source["active"];
	        this.reserved = source["reserved"];
	        this.remaining = source["remaining"];
	        this.leaseTime = source["leaseTime"];
	    }
	}
	export class InventoryView {
	    updatedAt: string;
	    error: string;
	    warnings: string[];
	    uptime: number;
	    summary: DeviceSummary;
	    devices: DeviceView[];
	    leases: LeaseView[];
	    static: StaticLeaseView[];
	
	    static createFrom(source: any = {}) {
	        return new InventoryView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updatedAt = source["updatedAt"];
	        this.error = source["error"];
	        this.warnings = source["warnings"];
	        this.uptime = source["uptime"];
	        this.summary = this.convertValues(source["summary"], DeviceSummary);
	        this.devices = this.convertValues(source["devices"], DeviceView);
	        this.leases = this.convertValues(source["leases"], LeaseView);
	        this.static = this.convertValues(source["static"], StaticLeaseView);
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
	export class LEDView {
	    name: string;
	    color: string;
	    blinking: boolean;
	    brightness: number;
	
	    static createFrom(source: any = {}) {
	        return new LEDView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.color = source["color"];
	        this.blinking = source["blinking"];
	        this.brightness = source["brightness"];
	    }
	}
	
	export class MemoryView {
	    available: boolean;
	    totalKB: number;
	    usedKB: number;
	    cacheKB: number;
	    freeKB: number;
	    usedPercent: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new MemoryView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.totalKB = source["totalKB"];
	        this.usedKB = source["usedKB"];
	        this.cacheKB = source["cacheKB"];
	        this.freeKB = source["freeKB"];
	        this.usedPercent = source["usedPercent"];
	        this.error = source["error"];
	    }
	}
	export class SeriesView {
	    t: number[];
	    rx: number[];
	    tx: number[];
	
	    static createFrom(source: any = {}) {
	        return new SeriesView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.t = source["t"];
	        this.rx = source["rx"];
	        this.tx = source["tx"];
	    }
	}
	export class LiveView {
	    updatedAt: string;
	    error: string;
	    hasRate: boolean;
	    rxBps: number;
	    txBps: number;
	    rxTotal: number;
	    txTotal: number;
	    series: SeriesView;
	    memory: MemoryView;
	
	    static createFrom(source: any = {}) {
	        return new LiveView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updatedAt = source["updatedAt"];
	        this.error = source["error"];
	        this.hasRate = source["hasRate"];
	        this.rxBps = source["rxBps"];
	        this.txBps = source["txBps"];
	        this.rxTotal = source["rxTotal"];
	        this.txTotal = source["txTotal"];
	        this.series = this.convertValues(source["series"], SeriesView);
	        this.memory = this.convertValues(source["memory"], MemoryView);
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
	
	export class NetworkView {
	    on: boolean;
	    enabled: boolean;
	    ssid: string;
	    security: string;
	    hidden: boolean;
	    clients: number;
	    bands: BandView[];
	    address: string;
	    dhcpRange: string;
	
	    static createFrom(source: any = {}) {
	        return new NetworkView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.on = source["on"];
	        this.enabled = source["enabled"];
	        this.ssid = source["ssid"];
	        this.security = source["security"];
	        this.hidden = source["hidden"];
	        this.clients = source["clients"];
	        this.bands = this.convertValues(source["bands"], BandView);
	        this.address = source["address"];
	        this.dhcpRange = source["dhcpRange"];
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
	export class PinholeView {
	    id: string;
	    name: string;
	    protocol: string;
	    port: string;
	    destination: string;
	    deviceName: string;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PinholeView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	        this.port = source["port"];
	        this.destination = source["destination"];
	        this.deviceName = source["deviceName"];
	        this.enabled = source["enabled"];
	    }
	}
	
	export class RuleView {
	    id: string;
	    name: string;
	    protocol: string;
	    externalPort: string;
	    internalPort: string;
	    destination: string;
	    deviceName: string;
	    enabled: boolean;
	    active: boolean;
	    sourcePrefix: string;
	    leaseSeconds: number;
	
	    static createFrom(source: any = {}) {
	        return new RuleView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	        this.externalPort = source["externalPort"];
	        this.internalPort = source["internalPort"];
	        this.destination = source["destination"];
	        this.deviceName = source["deviceName"];
	        this.enabled = source["enabled"];
	        this.active = source["active"];
	        this.sourcePrefix = source["sourcePrefix"];
	        this.leaseSeconds = source["leaseSeconds"];
	    }
	}
	export class SecurityView {
	    updatedAt: string;
	    error: string;
	    warnings: string[];
	    firewall: string;
	    level: string;
	    ipv6Level: string;
	    upnp: boolean;
	    pingKnown: boolean;
	    pingIPv4: boolean;
	    pingIPv6: boolean;
	    forwards: RuleView[];
	    upnpRules: RuleView[];
	    pinholes: PinholeView[];
	    dmz: DMZView[];
	    dmzEnabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SecurityView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updatedAt = source["updatedAt"];
	        this.error = source["error"];
	        this.warnings = source["warnings"];
	        this.firewall = source["firewall"];
	        this.level = source["level"];
	        this.ipv6Level = source["ipv6Level"];
	        this.upnp = source["upnp"];
	        this.pingKnown = source["pingKnown"];
	        this.pingIPv4 = source["pingIPv4"];
	        this.pingIPv6 = source["pingIPv6"];
	        this.forwards = this.convertValues(source["forwards"], RuleView);
	        this.upnpRules = this.convertValues(source["upnpRules"], RuleView);
	        this.pinholes = this.convertValues(source["pinholes"], PinholeView);
	        this.dmz = this.convertValues(source["dmz"], DMZView);
	        this.dmzEnabled = source["dmzEnabled"];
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
	
	
	export class WANView {
	    connected: boolean;
	    linkState: string;
	    connectionState: string;
	    linkType: string;
	    protocol: string;
	    ipv4: string;
	    gateway: string;
	    ipv6: string;
	    prefix: string;
	    dnsv4: string[];
	    dnsv6: string[];
	    mac: string;
	    lastError: string;
	
	    static createFrom(source: any = {}) {
	        return new WANView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.linkState = source["linkState"];
	        this.connectionState = source["connectionState"];
	        this.linkType = source["linkType"];
	        this.protocol = source["protocol"];
	        this.ipv4 = source["ipv4"];
	        this.gateway = source["gateway"];
	        this.ipv6 = source["ipv6"];
	        this.prefix = source["prefix"];
	        this.dnsv4 = source["dnsv4"];
	        this.dnsv6 = source["dnsv6"];
	        this.mac = source["mac"];
	        this.lastError = source["lastError"];
	    }
	}
	export class Tier1View {
	    updatedAt: string;
	    reachable: boolean;
	    error: string;
	    host: string;
	    wan: WANView;
	    gateway: GatewayView;
	    leds: LEDView[];
	    extenders: ExtenderView[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Tier1View(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updatedAt = source["updatedAt"];
	        this.reachable = source["reachable"];
	        this.error = source["error"];
	        this.host = source["host"];
	        this.wan = this.convertValues(source["wan"], WANView);
	        this.gateway = this.convertValues(source["gateway"], GatewayView);
	        this.leds = this.convertValues(source["leds"], LEDView);
	        this.extenders = this.convertValues(source["extenders"], ExtenderView);
	        this.warnings = source["warnings"];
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
	
	export class WifiView {
	    updatedAt: string;
	    error: string;
	    warnings: string[];
	    main: NetworkView;
	    guest: NetworkView;
	    extra: BandView[];
	    radios: RadioView[];
	    gatewayLed: number;
	    extenders: ExtenderDetailView[];
	
	    static createFrom(source: any = {}) {
	        return new WifiView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updatedAt = source["updatedAt"];
	        this.error = source["error"];
	        this.warnings = source["warnings"];
	        this.main = this.convertValues(source["main"], NetworkView);
	        this.guest = this.convertValues(source["guest"], NetworkView);
	        this.extra = this.convertValues(source["extra"], BandView);
	        this.radios = this.convertValues(source["radios"], RadioView);
	        this.gatewayLed = source["gatewayLed"];
	        this.extenders = this.convertValues(source["extenders"], ExtenderDetailView);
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
	export class WriteResult {
	    ok: boolean;
	    sent: boolean;
	    message: string;
	    seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new WriteResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.sent = source["sent"];
	        this.message = source["message"];
	        this.seconds = source["seconds"];
	    }
	}

}

