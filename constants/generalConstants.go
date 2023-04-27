package constants

import "time"

// Version constant
const VERSION_NUMBER = "V1"

// Endpoint constants
const DEFAULT_PATH = "/"
const STATUS_ENDPOINT_PATH = "/energy/v1/status/"
const CURRENT_ENDPOINT_PATH = "/energy/v1/renewables/current/"
const HISTORY_ENDPOINT_PATH = "/energy/v1/renewables/history/"
const NOTIFICATIONS_ENDPOINT_PATH = "/energy/v1/notifications"

// API endpoint constants
const REST_COUNTRIES_PATH = "http://129.241.150.113:8080/"
const REST_COUNTRIES_PATH_ALPHA = "http://129.241.150.113:8080/v3.1/alpha/"
const REST_COUNTRIES_PATH_NAME = "http://129.241.150.113:8080/v3.1/name/"
const FULLTEXT_TRUE = "?fullText=true"

// Cache constant
const UPDATE_TIME_FOR_BORDER_COUNTRY_CACHE = 60 * time.Second
