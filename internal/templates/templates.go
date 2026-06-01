package templates

import (
	"embed"
	"strings"
)

//go:embed files/*
var _templatesFS embed.FS

var (
	MainDart          string
	AppDart           string
	AppRouterDart     string
	AppThemeDart      string
	DioClientDart     string
	LoggerServiceDart string
	AppConfigDart     string
	LocalStorageDart  string
	ValidatorsDart    string
	WidgetTestDart    string
	CursorRules       string
	L10nYaml          string
	ResponsiveLayout      string
	AppArbTmpl            string
	AppL10nTmpl           string
	MainDevelopmentDart   string
	MainStagingDart       string
	MainProductionDart    string
	AppErrorDart          string
	ErrorViewDart         string
	RetryInterceptorDart  string
	ThemeProviderDart     string
	SecretStorageDart     string
	PermissionManagerDart string
	PermissionProviderDart string
	PermissionScreenDart  string
	PlatformServiceDart    string
	ImageCacheServiceDart  string
	AppUpdateServiceDart        string
	ShareServiceDart            string
	ConnectivityServiceDart     string
	BiometricAuthServiceDart    string
	InAppReviewServiceDart      string
	NotificationServiceDart     string
	FilePickerServiceDart       string
	NetworkLoggerInterceptorDart string
	HapticServiceDart           string
	PaginatedListDart           string
	RefreshableWidgetDart       string
	StateWidgetsDart            string
	DebouncerDart               string
	FormValidatorDart           string
	ApiCacheServiceDart         string
	DeepLinkServiceDart         string
	SplashScreenDart            string
	AuthServiceDart             string
	AuthInterceptorDart         string
)

var (
	_featureModelDart        string
	_featureRepositoryDart   string
	_featureProviderDart     string
	_featureScreenDart       string
)

func init() {
	MainDart = load("files/main.dart")
	AppDart = load("files/app.dart")
	AppRouterDart = load("files/app_router.dart")
	AppThemeDart = load("files/app_theme.dart")
	DioClientDart = load("files/dio_client.dart")
	LoggerServiceDart = load("files/logger_service.dart")
	AppConfigDart = load("files/app_config.dart")
	LocalStorageDart = load("files/local_storage_service.dart")
	ValidatorsDart = load("files/validators.dart")
	WidgetTestDart = load("files/widget_test.dart")

	CursorRules = load("files/cursorrules.txt")
	L10nYaml = load("files/l10n.yaml")
	ResponsiveLayout = load("files/responsive_layout.dart")
	AppArbTmpl = load("files/app.arb")
	AppL10nTmpl = load("files/app_l10n.dart")
	MainDevelopmentDart = load("files/main_development.dart")
	MainStagingDart = load("files/main_staging.dart")
	MainProductionDart = load("files/main_production.dart")
	AppErrorDart = load("files/app_error.dart")
	ErrorViewDart = load("files/error_view.dart")
	RetryInterceptorDart = load("files/retry_interceptor.dart")
	ThemeProviderDart = load("files/theme_provider.dart")
	SecretStorageDart = load("files/secret_storage_service.dart")
	PermissionManagerDart = load("files/permission_manager.dart")
	PermissionProviderDart = load("files/permission_provider.dart")
	PermissionScreenDart = load("files/permission_screen.dart")
	PlatformServiceDart = load("files/platform_service.dart")
	ImageCacheServiceDart = load("files/image_cache_service.dart")
	AppUpdateServiceDart = load("files/app_update_service.dart")
	ShareServiceDart = load("files/share_service.dart")
	ConnectivityServiceDart = load("files/connectivity_service.dart")
	BiometricAuthServiceDart = load("files/biometric_auth_service.dart")
	InAppReviewServiceDart = load("files/in_app_review_service.dart")
	NotificationServiceDart = load("files/notification_service.dart")
	FilePickerServiceDart = load("files/file_picker_service.dart")
	NetworkLoggerInterceptorDart = load("files/network_logger_interceptor.dart")
	HapticServiceDart = load("files/haptic_service.dart")
	PaginatedListDart = load("files/paginated_list.dart")
	RefreshableWidgetDart = load("files/refreshable_widget.dart")
	StateWidgetsDart = load("files/state_widgets.dart")
	DebouncerDart = load("files/debouncer.dart")
	FormValidatorDart = load("files/form_validator.dart")
	ApiCacheServiceDart = load("files/api_cache_service.dart")
	DeepLinkServiceDart = load("files/deep_link_service.dart")
	SplashScreenDart = load("files/splash_screen.dart")
	AuthServiceDart = load("files/auth_service.dart")
	AuthInterceptorDart = load("files/auth_interceptor.dart")
	_featureModelDart = load("files/feature_model.dart")
	_featureRepositoryDart = load("files/feature_repository.dart")
	_featureProviderDart = load("files/feature_provider.dart")
	_featureScreenDart = load("files/feature_screen.dart")
}

func load(path string) string {
	data, err := _templatesFS.ReadFile(path)
	if err != nil {
		panic("templates: failed to embed " + path + ": " + err.Error())
	}
	return string(data)
}

func FeatureModelDart(featureName, className string) string {
	s := strings.ReplaceAll(_featureModelDart, "{{featureName}}", featureName)
	return strings.ReplaceAll(s, "{{className}}", className)
}

func FeatureRepositoryDart(featureName, className string) string {
	s := strings.ReplaceAll(_featureRepositoryDart, "{{featureName}}", featureName)
	return strings.ReplaceAll(s, "{{className}}", className)
}

func FeatureProviderDart(featureName, className string) string {
	s := strings.ReplaceAll(_featureProviderDart, "{{featureName}}", featureName)
	return strings.ReplaceAll(s, "{{className}}", className)
}

func FeatureScreenDart(featureName, className string) string {
	s := strings.ReplaceAll(_featureScreenDart, "{{featureName}}", featureName)
	return strings.ReplaceAll(s, "{{className}}", className)
}

func AppArb(locale string) string {
	return strings.ReplaceAll(AppArbTmpl, "{{locale}}", locale)
}

func AppL10nDart(locales []string) string {
	var sb strings.Builder
	for i, loc := range locales {
		if i > 0 {
			sb.WriteString(",\n")
		}
		sb.WriteString("        Locale('" + loc + "')")
	}
	return strings.ReplaceAll(AppL10nTmpl, "{{supportedLocales}}", sb.String())
}
