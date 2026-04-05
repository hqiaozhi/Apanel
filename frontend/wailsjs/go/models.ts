export namespace model {
	
	export class SSHServer {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    user: string;
	    password: string;
	    status: string;
	    lastCheck: string;
	
	    static createFrom(source: any = {}) {
	        return new SSHServer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.password = source["password"];
	        this.status = source["status"];
	        this.lastCheck = source["lastCheck"];
	    }
	}
	export class ServerStats {
	    cpuPercent: string;
	    memUsed: string;
	    memTotal: string;
	    memPercent: string;
	    diskUsed: string;
	    diskTotal: string;
	    diskPercent: string;
	    loadAvg: string;
	    uptime: string;
	    netRx: string;
	    netTx: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpuPercent = source["cpuPercent"];
	        this.memUsed = source["memUsed"];
	        this.memTotal = source["memTotal"];
	        this.memPercent = source["memPercent"];
	        this.diskUsed = source["diskUsed"];
	        this.diskTotal = source["diskTotal"];
	        this.diskPercent = source["diskPercent"];
	        this.loadAvg = source["loadAvg"];
	        this.uptime = source["uptime"];
	        this.netRx = source["netRx"];
	        this.netTx = source["netTx"];
	    }
	}
	export class ServerDetail {
	    server?: SSHServer;
	    stats?: ServerStats;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.server = this.convertValues(source["server"], SSHServer);
	        this.stats = this.convertValues(source["stats"], ServerStats);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice) {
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

