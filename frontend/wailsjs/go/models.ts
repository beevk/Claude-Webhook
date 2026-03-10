export namespace models {
	
	export class HookConfig {
	    eventType: string;
	    displayName: string;
	    enabled: boolean;
	    soundFile: string;
	
	    static createFrom(source: any = {}) {
	        return new HookConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eventType = source["eventType"];
	        this.displayName = source["displayName"];
	        this.enabled = source["enabled"];
	        this.soundFile = source["soundFile"];
	    }
	}
	export class HookEvent {
	    agentId: string;
	    eventType: string;
	    timestamp: number;
	    data: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new HookEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agentId = source["agentId"];
	        this.eventType = source["eventType"];
	        this.timestamp = source["timestamp"];
	        this.data = source["data"];
	    }
	}
	export class SoundInfo {
	    name: string;
	    bundled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SoundInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.bundled = source["bundled"];
	    }
	}

}

