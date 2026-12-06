declare namespace Panel {

    interface Info extends ItemInfo {

    }

    interface ItemExtraLink {
        title: string
        url: string
    }

    interface ItemInfo extends Common.InfoBase {
        icon: ItemIcon | null
        title: string
        url: string
        urlTitle?: string
        sort?: number
        pinned?: boolean
        lanUrl?: string
        extraLinks?: ItemExtraLink[]
        description?: string
        note?: string
        openMethod: number
        itemIconGroupId?: number
    }

    interface ItemIconGroup extends Common.InfoBase {
        icon?: string
        title?: string
        description?: string
        sort?: number
        groupType?: 'website' | 'webpage'
        isPrivate?: boolean
        items?: ItemInfo[]
    }

    interface ItemIcon {
        itemType: number
        src?: string
        text?: string
        backgroundColor?: string
        scale?: number
    }

    interface IgoutuSearchItem {
        id: string
        name: string
        commonName: string
        category: string
        platform: string
        isColor: boolean
        isMono?: boolean
        previewUrl: string
        downloaded: boolean
        localSrc?: string
    }

    interface IgoutuSearchResult {
        query: string
        total: number
        items: IgoutuSearchItem[]
    }

    interface IgoutuDownloadResult {
        id: number
        sourceId: string
        src: string
        fileName: string
        reused: boolean
    }

    interface IconifySearchItem {
        id: string
        prefix: string
        name: string
        collection: string
        palette: boolean
        previewUrl: string
        downloaded: boolean
        localSrc?: string
    }

    interface IconifySearchResult {
        query: string
        total: number
        items: IconifySearchItem[]
    }

    interface IconifyDownloadResult {
        id: number
        sourceId: string
        src: string
        fileName: string
        reused: boolean
    }

    interface SiteIconCandidate {
        id: string
        host: string
        label: string
        source: string
        ext: string
        sizeBytes: number
        previewUrl: string
        downloaded: boolean
        localSrc?: string
    }

    interface SiteIconCandidatesResult {
        url: string
        host: string
        pageTitle: string
        items: SiteIconCandidate[]
    }

    interface SiteIconDownloadResult {
        src: string
        reused: boolean
    }

    interface State {
        rightSiderCollapsed: boolean
        leftSiderCollapsed: boolean
        networkMode: PanelStateNetworkModeEnum | null
        panelConfig: panelConfig
        groupsVersion?: number
    }

    interface panelConfig {
        backgroundImageSrc?: string
        backgroundBlur?: number
        backgroundMaskNumber?: number
        backgroundMaskLight?: number
        backgroundMaskDark?: number
        cleanCanvasMode?: boolean
        globalRadiusEnabled?: boolean
        globalRadiusPx?: number
        controlBgOpacity?: number
        iconStyle?: PanelPanelConfigStyleEnum
        iconTextColor?: string
        iconTextInfoHideDescription?: boolean
        iconTextIconHideTitle?: boolean
        logoText?: string
        logoImageSrc?: string
        topHeaderShow?: boolean
        topClockShow?: boolean
        topHeaderTitleSizePx?: number
        topHeaderTitleColor?: string
        topHeaderTitleBold?: boolean
        topHeaderSepColor?: string
        topHeaderSepBold?: boolean
        topClockTimeSizePx?: number
        topClockTimeColor?: string
        topClockTimeBold?: boolean
        topClockDateSizePx?: number
        topClockDateColor?: string
        topClockDateBold?: boolean
        clockShowSecond?: boolean
        clockColor?: string
        searchBoxShow?: boolean
        searchBoxSearchIcon?: boolean
        marginTop?: number
        marginBottom?: number
        marginUnit?: 'px' | '%'
        spacingVersion?: number
        maxWidth?: number
        maxWidthUnit: string
        marginX?: number
        paddingTop?: number
        paddingBottom?: number
        footerHtml?: string
        netModeChangeButtonShow?: boolean
        floatingToolsPosition?: 'right-top' | 'right-middle' | 'right-bottom'
        leftCatalogShow?: boolean
        rightScrollBarShow?: boolean

        // Spacing (px)
        searchToBelowGapPx?: number
        tabsToFirstGroupGapPx?: number
        groupToGroupGapPx?: number
        webpageListGapPx?: number
        iconRowGapPx?: number
        iconColGapPx?: number

        // Custom names for global multi-link slots (0-based slot index -> display name)
        linkSlotNames?: Record<string, string>
    }

    interface userConfig {
        panel: panelConfig
        searchEngine?: any
    }

    interface ItemIconSortRequest {
        sortItems: Common.SortItemRequest[]
        itemIconGroupId: number
    }
}
