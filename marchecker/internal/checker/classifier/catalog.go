package classifier

import "marchecker/pkg/models"

// DefaultCategories defines the 12 interactive tabs required by the specification.
func DefaultCategories() []models.Category {
	return []models.Category{
		{ID: "all", Name: "All services", NameRU: "Все сервисы", Icon: "layout-grid", SortOrder: 0},
		{ID: "socials", Name: "Socials", NameRU: "Соцсети", Icon: "globe", SortOrder: 1},
		{ID: "gaming", Name: "Gaming", NameRU: "Игры", Icon: "gamepad-2", SortOrder: 2},
		{ID: "mail", Name: "Mail services", NameRU: "Почтовые сервисы", Icon: "mail", SortOrder: 3},
		{ID: "marketplaces", Name: "Marketplaces", NameRU: "Маркетплейсы", Icon: "shopping-bag", SortOrder: 4},
		{ID: "finances", Name: "Finances", NameRU: "Финансы", Icon: "circle-dollar-sign", SortOrder: 5},
		{ID: "hostings", Name: "Hostings", NameRU: "Хостинги", Icon: "server", SortOrder: 6},
		{ID: "ai", Name: "Artificial intelligence", NameRU: "ИИ-сервисы", Icon: "bot", SortOrder: 7},
		{ID: "advertising", Name: "Advertising", NameRU: "Реклама", Icon: "megaphone", SortOrder: 8},
		{ID: "casino", Name: "Casino & betting", NameRU: "Казино и ставки", Icon: "dices", SortOrder: 9},
		{ID: "streaming", Name: "Music & streaming", NameRU: "Музыка и стриминг", Icon: "music", SortOrder: 10},
		{ID: "vpn", Name: "VPN", NameRU: "VPN", Icon: "shield", SortOrder: 11},
	}
}

func svc(id, cat, name, desc, descRU string, domains, hints []string, iconKey, color string, hasSettings bool, order int) models.Service {
	return models.Service{
		ID:              id,
		CategoryID:      cat,
		Name:            name,
		Description:     desc,
		DescriptionRU:   descRU,
		Domains:         domains,
		CookieHints:     hints,
		IconKey:         iconKey,
		AccentColor:     color,
		HasSettings:     hasSettings,
		CustomDomains:   []string{},
		RequiredCookies: []string{},
		ExpiryWarnDays:  7,
		SortOrder:       order,
	}
}

// DefaultServices returns the built-in catalog of exactly 75 services.
// Every description accurately reflects strictly local cookie analysis (no remote checks).
func DefaultServices() []models.Service {
	return []models.Service{
		// Socials (10)
		svc("discord", "socials", "Discord", "Domain match, expiry & security flag audit for web cookies", "Проверка домена, срока действия и флагов безопасности web-cookie", []string{"discord.com", "discordapp.com"}, []string{"__dcfduid", "__sdcfduid", "cf_clearance"}, "message-square", "#5865F2", true, 10),
		svc("facebook", "socials", "Facebook", "Session cookie structure, SameSite & duplicate detection", "Анализ структуры cookie, SameSite и поиск дубликатов", []string{"facebook.com", "fb.com"}, []string{"c_user", "xs", "datr", "sb"}, "users", "#1877F2", true, 20),
		svc("instagram", "socials", "Instagram", "Domain validation, HttpOnly flags & expiration analysis", "Проверка домена, HttpOnly-флагов и сроков действия", []string{"instagram.com"}, []string{"ds_user_id", "csrftoken", "mid"}, "camera", "#E1306C", true, 30),
		svc("linkedin", "socials", "LinkedIn", "Auth cookie naming hygiene, Secure flag & expiry audit", "Проверка структуры cookie, Secure-флага и срока действия", []string{"linkedin.com"}, []string{"li_at", "JSESSIONID", "bcookie"}, "briefcase", "#0A66C2", true, 40),
		svc("pinterest", "socials", "Pinterest", "Cookie format checks, domain scoping & duplicates scan", "Валидация формата, области домена и поиск дубликатов", []string{"pinterest.com"}, []string{"_auth", "_pinterest_sess"}, "bookmark", "#E60023", false, 50),
		svc("reddit", "socials", "Reddit", "Session metadata, expiry window & SameSite policy audit", "Метаданные cookie, срок действия и политика SameSite", []string{"reddit.com"}, []string{"reddit_session", "token_v2", "loid"}, "message-circle", "#FF4500", true, 60),
		svc("telegram", "socials", "Telegram Web", "Domain scope, expiration timestamps & structural checks", "Проверка домена, сроков хранения и структуры записей", []string{"telegram.org", "web.telegram.org"}, []string{"stel_ssid", "stel_token"}, "send", "#26A5E4", false, 70),
		svc("tiktok", "socials", "TikTok", "Security attributes, expiry tracking & duplicate report", "Атрибуты безопасности, срок действия и дубликаты", []string{"tiktok.com"}, []string{"sessionid", "tt_csrf_token", "msToken"}, "video", "#111827", true, 80),
		svc("twitch", "socials", "Twitch", "Cookie validity, HttpOnly coverage & domain matching", "Корректность записей, HttpOnly и привязка к домену", []string{"twitch.tv"}, []string{"auth-token", "unique_id", "twilight-user"}, "tv", "#9146FF", false, 90),
		svc("x", "socials", "X (Twitter)", "Domain classification, auth-cookie hygiene & expiry audit", "Классификация домена, флаги безопасности и срок действия", []string{"x.com", "twitter.com"}, []string{"auth_token", "ct0", "twid"}, "at-sign", "#0F172A", true, 100),

		// Gaming (10)
		svc("battlenet", "gaming", "Battle.net", "Domain matching, cookie expiry & security attribute audit", "Проверка домена, срока действия и флагов безопасности", []string{"battle.net", "blizzard.com"}, []string{"BA-tassadar", "JSESSIONID"}, "swords", "#00AEFF", false, 110),
		svc("brawlstars", "gaming", "Brawl Stars", "Supercell ID domain check, structure & expiry analysis", "Проверка домена Supercell ID, структуры и срока действия", []string{"brawlstars.com", "supercell.com"}, []string{"sc_id", "session"}, "trophy", "#F59E0B", false, 120),
		svc("clashofclans", "gaming", "Clash of Clans", "Supercell portal cookie syntax, duplicates & flag checks", "Синтаксис cookie Supercell, дубликаты и атрибуты", []string{"clashofclans.com", "supercell.com"}, []string{"sc_id", "csrftoken"}, "shield", "#D97706", false, 130),
		svc("clashroyale", "gaming", "Clash Royale", "Domain scoping, expiration status & metadata summary", "Проверка домена, статуса истечения и метаданных", []string{"clashroyale.com", "supercell.com"}, []string{"sc_id", "session"}, "crown", "#2563EB", false, 140),
		svc("epicgames", "gaming", "Epic Games", "Cookie structure, Secure/HttpOnly & duplicate detection", "Структура cookie, Secure/HttpOnly и поиск дубликатов", []string{"epicgames.com"}, []string{"EPIC_SESSION_AP", "EPIC_SSO"}, "gamepad-2", "#1F2937", true, 150),
		svc("roblox", "gaming", "Roblox", "Security flag hygiene, domain match & expiry tracking", "Гигиена флагов безопасности, домен и срок действия", []string{"roblox.com"}, []string{".ROBLOSECURITY", "GuestData"}, "box", "#111827", true, 160),
		svc("riotgames", "gaming", "Riot Games", "Auth cookie presence, SameSite & expiration checks", "Наличие ключевых имён cookie, SameSite и срок действия", []string{"riotgames.com", "playvalorant.com", "leagueoflegends.com"}, []string{"ssid", "sub", "clid"}, "flame", "#D32936", false, 170),
		svc("steam", "gaming", "Steam", "Community/store cookie format, Secure flags & duplicates", "Формат cookie магазина, Secure-флаги и дубликаты", []string{"steampowered.com", "steamcommunity.com"}, []string{"steamLoginSecure", "sessionid"}, "gamepad", "#1B2838", true, 180),
		svc("ubisoft", "gaming", "Ubisoft Connect", "Domain classification, expiry window & syntax validation", "Классификация домена, срок действия и валидация", []string{"ubisoft.com", "ubi.com"}, []string{"ubi-ticket", "session"}, "compass", "#0070FF", false, 190),
		svc("xbox", "gaming", "Xbox Live", "Microsoft gaming cookie flags, duplicates & expiry audit", "Флаги cookie Xbox, дубликаты и срок действия", []string{"xbox.com", "live.com"}, []string{"XBLLive", "XSTSToken"}, "disc", "#107C10", false, 200),

		// Mail services (7)
		svc("abvbg", "mail", "ABV.bg", "Domain match, mailbox cookie structure & expiry check", "Проверка домена, структуры и срока действия cookie", []string{"abv.bg"}, []string{"ABV_SESSION", "uid"}, "mail", "#16A34A", true, 210),
		svc("aolmail", "mail", "AOL Mail", "Cookie syntax, Secure/HttpOnly & duplicate detection", "Синтаксис cookie, Secure/HttpOnly и дубликаты", []string{"aol.com", "mail.aol.com"}, []string{"A", "B", "T", "Y"}, "mail", "#0F172A", true, 220),
		svc("gmail", "mail", "Gmail", "Google mail cookie scoping, SameSite & expiry analysis", "Область домена, SameSite и срок действия cookie Google", []string{"mail.google.com", "google.com"}, []string{"SID", "HSID", "SSID", "SAPISID"}, "mail", "#EA4335", true, 230),
		svc("outlook", "mail", "Outlook / Live", "Microsoft mail cookie hygiene, flags & duplicate audit", "Анализ флагов безопасности, структуры и дубликатов", []string{"outlook.com", "outlook.live.com", "hotmail.com"}, []string{"MSPAuth", "RPSSecAuth", "ANON"}, "inbox", "#0078D4", true, 240),
		svc("protonmail", "mail", "Proton Mail", "Zero-trust cookie attribute checks & expiration audit", "Проверка атрибутов безопасности и сроков действия", []string{"proton.me", "protonmail.com"}, []string{"AUTH", "REFRESH"}, "lock", "#6D4AFF", true, 250),
		svc("yahoomail", "mail", "Yahoo Mail", "Domain scoping, expiry alerts & format validation", "Проверка домена, сроков действия и формата", []string{"yahoo.com", "mail.yahoo.com"}, []string{"Y", "T", "A1", "A3"}, "mail", "#6001D2", true, 260),
		svc("yandexmail", "mail", "Yandex Mail", "Cookie validity, Secure/HttpOnly & duplicate scan", "Валидация cookie, Secure/HttpOnly и поиск дубликатов", []string{"yandex.ru", "yandex.com", "mail.yandex.ru"}, []string{"Session_id", "sessionid2", "yandexuid"}, "mail", "#FC3F1D", true, 270),

		// Marketplaces (10)
		svc("airbnb", "marketplaces", "Airbnb", "Domain matching, cookie expiry & attribute hygiene", "Проверка домена, срока действия и атрибутов", []string{"airbnb.com"}, []string{"_aat", "_user_attributes"}, "home", "#FF5A5F", false, 280),
		svc("aliexpress", "marketplaces", "AliExpress", "Marketplace cookie syntax, duplicates & expiry report", "Синтаксис cookie, дубликаты и отчёт о сроке действия", []string{"aliexpress.com"}, []string{"aep_usuc_f", "xman_t", "xman_us_f"}, "shopping-bag", "#FF4747", false, 290),
		svc("amazon", "marketplaces", "Amazon", "Multi-region domain match, Secure flags & expiry audit", "Мультирегиональные домены, Secure и срок действия", []string{"amazon.com", "amazon.de", "amazon.co.uk"}, []string{"session-id", "ubid-main", "at-main"}, "package", "#FF9900", true, 300),
		svc("booking", "marketplaces", "Booking.com", "Session structure, HttpOnly coverage & expiry checks", "Структура сессии, HttpOnly и проверка сроков", []string{"booking.com"}, []string{"bkng", "pcm_consent"}, "building-2", "#003580", false, 310),
		svc("ebay", "marketplaces", "eBay", "Cookie format checks, domain scope & duplicate audit", "Формат cookie, область домена и дубликаты", []string{"ebay.com"}, []string{"nonsession", "dp1", "s"}, "tag", "#E53238", true, 320),
		svc("etsy", "marketplaces", "Etsy", "Domain classification, SameSite & expiry tracking", "Классификация домена, SameSite и срок действия", []string{"etsy.com"}, []string{"uaid", "fve"}, "store", "#F1641E", false, 330),
		svc("ozon", "marketplaces", "Ozon", "Local cookie integrity, flags & expiration analysis", "Целостность записей, флаги и срок действия", []string{"ozon.ru"}, []string{"__Secure-access-token", "abt_data"}, "shopping-cart", "#005BFF", false, 340),
		svc("shopify", "marketplaces", "Shopify", "Storefront & admin cookie flags, expiry & duplicates", "Флаги cookie витрины и админки, срок действия", []string{"shopify.com", "myshopify.com"}, []string{"_shopify_s", "_shopify_y"}, "shopping-bag", "#95BF47", false, 350),
		svc("walmart", "marketplaces", "Walmart", "Domain match, format validation & security attributes", "Проверка домена, формата и атрибутов безопасности", []string{"walmart.com"}, []string{"auth", "CID", "SPID"}, "shopping-cart", "#0071CE", false, 360),
		svc("wildberries", "marketplaces", "Wildberries", "Cookie syntax, expiration checks & duplicate scan", "Синтаксис cookie, проверка сроков и дубликатов", []string{"wildberries.ru", "wb.ru"}, []string{"WILDAUTHNEW_V3", "wbx-validation-key"}, "shopping-bag", "#CB11AB", false, 370),

		// Finances (8)
		svc("binance", "finances", "Binance", "Strict Secure/HttpOnly audit, expiry & duplicate scan", "Строгая проверка Secure/HttpOnly, сроков и дубликатов", []string{"binance.com"}, []string{"p20t", "cr00", "bnc-uuid"}, "coins", "#F0B90B", true, 380),
		svc("bybit", "finances", "Bybit", "Domain structure, security flag hygiene & expiry audit", "Структура домена, флаги безопасности и срок действия", []string{"bybit.com"}, []string{"secure-token", "deviceId"}, "candlestick-chart", "#F7A600", true, 390),
		svc("coinbase", "finances", "Coinbase", "Cookie attribute checks, SameSite & expiration status", "Атрибуты cookie, SameSite и статус истечения", []string{"coinbase.com"}, []string{"_coinbase_session", "cb_dm"}, "circle-dollar-sign", "#0052FF", true, 400),
		svc("kraken", "finances", "Kraken", "Session metadata, Secure flags & duplicate detection", "Метаданные cookie, Secure-флаги и дубликаты", []string{"kraken.com"}, []string{"__cf_bm", "kraken_session"}, "waves", "#5741D9", true, 410),
		svc("okx", "finances", "OKX", "Domain match, expiration alerts & security flag review", "Проверка домена, сроков и флагов безопасности", []string{"okx.com"}, []string{"locale", "devId"}, "hex", "#111827", true, 420),
		svc("paypal", "finances", "PayPal", "High-sensitivity cookie masking, flags & expiry audit", "Строгое маскирование, флаги и срок действия", []string{"paypal.com"}, []string{"LANG", "TLTSID", "X-PP-SILOVER"}, "wallet", "#003087", true, 430),
		svc("stripe", "finances", "Stripe", "Dashboard cookie hygiene, SameSite & duplicate report", "Гигиена cookie, SameSite и отчёт о дубликатах", []string{"stripe.com"}, []string{"__stripe_mid", "__stripe_sid", "cid"}, "credit-card", "#635BFF", true, 440),
		svc("wise", "finances", "Wise", "Domain scope, HttpOnly coverage & expiry verification", "Область домена, HttpOnly и проверка сроков", []string{"wise.com"}, []string{"xsrf-token", "tw_locale"}, "arrow-left-right", "#9FE870", true, 450),

		// Hostings (7)
		svc("cloudflare", "hostings", "Cloudflare", "Dashboard cookie syntax, Secure flags & expiry audit", "Синтаксис cookie, Secure-флаги и срок действия", []string{"cloudflare.com"}, []string{"__cf_bm", "cf_clearance", "vses2"}, "cloud", "#F38020", true, 460),
		svc("digitalocean", "hostings", "DigitalOcean", "Domain matching, HttpOnly checks & duplicate detection", "Проверка домена, HttpOnly и поиск дубликатов", []string{"digitalocean.com"}, []string{"_digitalocean2_session_v2"}, "server", "#0080FF", true, 470),
		svc("github", "hostings", "GitHub", "Auth cookie flag hygiene, SameSite & expiry check", "Флаги безопасности cookie, SameSite и срок действия", []string{"github.com"}, []string{"user_session", "logged_in", "_gh_sess"}, "git-branch", "#24292F", true, 480),
		svc("gitlab", "hostings", "GitLab", "Session cookie structure, Secure/HttpOnly & duplicates", "Структура cookie, Secure/HttpOnly и дубликаты", []string{"gitlab.com"}, []string{"_gitlab_session", "known_sign_in"}, "git-merge", "#FC6D26", true, 490),
		svc("godaddy", "hostings", "GoDaddy", "Domain classification, format check & expiry window", "Классификация домена, формат и срок действия", []string{"godaddy.com"}, []string{"auth_idp", "info_idp"}, "globe", "#1BDBDB", false, 500),
		svc("hetzner", "hostings", "Hetzner", "Console cookie metadata, flags & expiration audit", "Метаданные cookie панели, флаги и срок действия", []string{"hetzner.com"}, []string{"hetzner_session"}, "hard-drive", "#D50C2D", false, 510),
		svc("namecheap", "hostings", "Namecheap", "Domain scoping, syntax checks & duplicate scan", "Область домена, синтаксис и поиск дубликатов", []string{"namecheap.com"}, []string{".NC_AUTH", "ASP.NET_SessionId"}, "link", "#DE3723", false, 520),

		// Artificial intelligence (6)
		svc("chatgpt", "ai", "ChatGPT", "Cookie structure, expiration window & Secure/HttpOnly", "Структура cookie, срок действия и Secure/HttpOnly", []string{"chatgpt.com", "chat.openai.com"}, []string{"__Secure-next-auth.session-token", "oai-did"}, "sparkles", "#10A37F", true, 530),
		svc("claude", "ai", "Claude", "Auth cookie presence, SameSite & expiry inspection", "Наличие ключевых имён cookie, SameSite и срок действия", []string{"claude.ai", "anthropic.com"}, []string{"sessionKey", "lastActiveOrg"}, "sun", "#D97757", true, 540),
		svc("gemini", "ai", "Gemini", "Domain scope, Google cookie flags & duplicate check", "Область домена, флаги cookie и дубликаты", []string{"gemini.google.com"}, []string{"__Secure-1PSID", "__Secure-3PSID"}, "stars", "#4285F4", true, 550),
		svc("midjourney", "ai", "Midjourney", "Cookie format validation, expiry & security attributes", "Валидация формата, срок действия и флаги", []string{"midjourney.com"}, []string{"__Host-Midjourney.AuthUserTokenV3"}, "palette", "#1E293B", false, 560),
		svc("openai", "ai", "OpenAI API", "Platform cookie hygiene, HttpOnly & expiry tracking", "Гигиена cookie платформы, HttpOnly и срок действия", []string{"platform.openai.com", "openai.com"}, []string{"oai-sc", "__cf_bm"}, "cpu", "#0F172A", true, 570),
		svc("perplexity", "ai", "Perplexity", "Domain matching, SameSite policy & duplicate report", "Проверка домена, SameSite и отчёт о дубликатах", []string{"perplexity.ai"}, []string{"__Secure-next-auth.session-token", "pplx.visitor-id"}, "search", "#20808D", false, 580),

		// Advertising (4)
		svc("googleads", "advertising", "Google Ads", "Ads console cookie scoping, flags & expiry analysis", "Область домена, флаги и срок действия cookie", []string{"ads.google.com", "adwords.google.com"}, []string{"SID", "SAPISID", "NID"}, "megaphone", "#4285F4", true, 590),
		svc("metaads", "advertising", "Meta Ads", "Business manager cookie syntax, SameSite & duplicates", "Синтаксис cookie, SameSite и поиск дубликатов", []string{"business.facebook.com", "adsmanager.facebook.com"}, []string{"c_user", "xs", "fr"}, "bar-chart-3", "#0668E1", true, 600),
		svc("microsoftads", "advertising", "Microsoft Ads", "Cookie structure, Secure flags & expiration audit", "Структура cookie, Secure-флаги и срок действия", []string{"ads.microsoft.com"}, []string{"MUID", "NAP"}, "presentation", "#00A4EF", false, 610),
		svc("tiktokads", "advertising", "TikTok Ads", "Ads portal cookie metadata, flags & duplicate scan", "Метаданные cookie, флаги и поиск дубликатов", []string{"ads.tiktok.com"}, []string{"sessionid_ss", "ttwid"}, "trending-up", "#FE2C55", false, 620),

		// Casino & betting (3)
		svc("bet365", "casino", "Bet365", "Domain match, cookie expiry & security flag check", "Проверка домена, срока действия и флагов", []string{"bet365.com"}, []string{"pstk", "rmbs"}, "dices", "#027B5B", false, 630),
		svc("draftkings", "casino", "DraftKings", "Cookie validity, HttpOnly flags & duplicate detection", "Корректность записей, HttpOnly и дубликаты", []string{"draftkings.com"}, []string{"DKSession", "auth"}, "trophy", "#53D337", false, 640),
		svc("stake", "casino", "Stake", "Format validation, SameSite & expiration tracking", "Валидация формата, SameSite и срок действия", []string{"stake.com"}, []string{"session", "cf_clearance"}, "spade", "#1475E1", false, 650),

		// Music & streaming (6)
		svc("boosty", "streaming", "Boosty", "Creator platform cookie structure, flags & expiry", "Структура cookie, флаги и срок действия", []string{"boosty.to"}, []string{"auth", "_clientId"}, "zap", "#F15F2C", false, 660),
		svc("disneyplus", "streaming", "Disney+", "Streaming cookie syntax, Secure flags & expiry audit", "Синтаксис cookie, Secure-флаги и срок действия", []string{"disneyplus.com"}, []string{"SWID", "s_ecid"}, "film", "#113CCF", false, 670),
		svc("netflix", "streaming", "Netflix", "Domain matching, HttpOnly hygiene & duplicate scan", "Проверка домена, HttpOnly и поиск дубликатов", []string{"netflix.com"}, []string{"NetflixId", "SecureNetflixId"}, "clapperboard", "#E50914", true, 680),
		svc("soundcloud", "streaming", "SoundCloud", "Cookie metadata, expiration check & format summary", "Метаданные cookie, срок действия и сводка формата", []string{"soundcloud.com"}, []string{"oauth_token", "sc_anonymous_id"}, "audio-lines", "#FF5500", false, 690),
		svc("spotify", "streaming", "Spotify", "Session cookie flags, SameSite & duplicate report", "Флаги cookie, SameSite и отчёт о дубликатах", []string{"spotify.com", "open.spotify.com"}, []string{"sp_dc", "sp_key", "sp_t"}, "music", "#1DB954", true, 700),
		svc("youtube", "streaming", "YouTube", "Domain scoping, expiry windows & security flag audit", "Область домена, сроки действия и флаги", []string{"youtube.com"}, []string{"SID", "SAPISID", "LOGIN_INFO", "VISITOR_INFO1_LIVE"}, "play-circle", "#FF0000", true, 710),

		// VPN (4)
		svc("expressvpn", "vpn", "ExpressVPN", "Portal cookie syntax, Secure/HttpOnly & expiry check", "Синтаксис cookie, Secure/HttpOnly и срок действия", []string{"expressvpn.com"}, []string{"_expressvpn_session"}, "shield-check", "#DA3940", false, 720),
		svc("mullvad", "vpn", "Mullvad", "Minimalist cookie hygiene audit & expiry validation", "Анализ гигиены cookie и проверка сроков действия", []string{"mullvad.net"}, []string{"sessionid"}, "shield", "#294D73", false, 730),
		svc("nordvpn", "vpn", "NordVPN", "Domain match, SameSite policy & duplicate detection", "Проверка домена, SameSite и поиск дубликатов", []string{"nordvpn.com", "nordaccount.com"}, []string{"nordvpn_session", "locale"}, "lock-keyhole", "#4687FF", false, 740),
		svc("protonvpn", "vpn", "Proton VPN", "Attribute security audit, flags & expiration check", "Аудит атрибутов безопасности, флагов и сроков", []string{"protonvpn.com", "account.proton.me"}, []string{"AUTH", "REFRESH"}, "shield-alert", "#6D4AFF", false, 750),
	}
}
