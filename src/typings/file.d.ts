declare namespace File {

	interface Info extends Common.InfoBase {
		src: string
		userId: number
		fileName: string
		method: number
		ext: string
		fileType?: 'icon' | 'wallpaper' | ''
		inUse?: boolean
		refCount?: number
		refs?: string[]
	}

}
