package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"flutter_scaffolder/internal/templates"
)

type fileEntry struct {
	Path    string
	Content string
}

func createDir(path string) error {
	return os.MkdirAll(path, 0755)
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

func toPascalCase(snake string) string {
	parts := strings.Split(snake, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

func ApplyPlatformService(projectPath string) error {
	fmt.Println("    [+] Applying platform service (open files/folders)...")

	files := []fileEntry{
		{"lib/core/services/platform_service.dart", templates.PlatformServiceDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	fmt.Println()
	fmt.Println("    [OK] Platform service applied successfully!")
	fmt.Println("    Use: PlatformService.openFile('/path/to/file.pdf')")
	return nil
}

func ApplyImageCacheService(projectPath string) error {
	fmt.Println("    [+] Applying image cache service...")

	files := []fileEntry{
		{"lib/core/services/image_cache_service.dart", templates.ImageCacheServiceDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	fmt.Println()
	fmt.Println("    [OK] Image cache service applied successfully!")
	fmt.Println("    Use: CachedNetworkImage(imageUrl: url)")
	fmt.Println("    Use: ref.read(imageCacheServiceProvider).precacheSingleImage(url)")
	return nil
}

func ApplyAppUpdateService(projectPath string) error {
	fmt.Println("    [+] Applying app update manager...")

	files := []fileEntry{
		{"lib/core/services/app_update_service.dart", templates.AppUpdateServiceDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	fmt.Println()
	fmt.Println("    [OK] App update manager applied successfully!")
	fmt.Println("    Use: ref.read(appUpdateProvider).showUpdateDialog(context, latestVersion: '2.0.0', androidPackage: 'com.example.app')")
	return nil
}

func ApplyShareService(projectPath string) error {
	fmt.Println("    [+] Applying share service...")
	files := []fileEntry{{"lib/core/services/share_service.dart", templates.ShareServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Share service applied successfully!")
	return nil
}

func ApplyConnectivityService(projectPath string) error {
	fmt.Println("    [+] Applying connectivity monitor...")
	files := []fileEntry{{"lib/core/services/connectivity_service.dart", templates.ConnectivityServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Connectivity monitor applied successfully!")
	return nil
}

func ApplyBiometricAuthService(projectPath string) error {
	fmt.Println("    [+] Applying biometric auth service...")
	files := []fileEntry{{"lib/core/services/biometric_auth_service.dart", templates.BiometricAuthServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Biometric auth applied successfully!")
	return nil
}

func ApplyInAppReviewService(projectPath string) error {
	fmt.Println("    [+] Applying in-app review service...")
	files := []fileEntry{{"lib/core/services/in_app_review_service.dart", templates.InAppReviewServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] In-app review applied successfully!")
	return nil
}

func ApplyNotificationService(projectPath string) error {
	fmt.Println("    [+] Applying local notifications service...")
	files := []fileEntry{{"lib/core/services/notification_service.dart", templates.NotificationServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Local notifications applied successfully!")
	fmt.Println("    Add notification icon to android/app/src/main/res/mipmap/")
	return nil
}

func ApplyFilePickerService(projectPath string) error {
	fmt.Println("    [+] Applying file picker service...")
	files := []fileEntry{{"lib/core/services/file_picker_service.dart", templates.FilePickerServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] File picker applied successfully!")
	return nil
}

func ApplyNetworkLoggerInterceptor(projectPath string) error {
	fmt.Println("    [+] Applying network logger interceptor...")
	files := []fileEntry{{"lib/core/network/network_logger_interceptor.dart", templates.NetworkLoggerInterceptorDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Network logger applied successfully!")
	fmt.Println("    Add to Dio: dio.interceptors.add(NetworkLoggerInterceptor())")
	return nil
}

func ApplyHapticService(projectPath string) error {
	fmt.Println("    [+] Applying haptic feedback service...")
	files := []fileEntry{{"lib/core/services/haptic_service.dart", templates.HapticServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Haptic feedback applied successfully!")
	fmt.Println("    Use: HapticService.light() / medium() / heavy() / click()")
	return nil
}

func ApplyPaginatedList(projectPath string) error {
	fmt.Println("    [+] Applying paginated list widget...")
	files := []fileEntry{{"lib/core/widgets/paginated_list.dart", templates.PaginatedListDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Paginated list applied successfully!")
	return nil
}

func ApplyRefreshableWidget(projectPath string) error {
	fmt.Println("    [+] Applying pull-to-refresh widget...")
	files := []fileEntry{{"lib/core/widgets/refreshable_widget.dart", templates.RefreshableWidgetDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Pull-to-refresh applied successfully!")
	return nil
}

func ApplyStateWidgets(projectPath string) error {
	fmt.Println("    [+] Applying state widgets (empty/error/loading)...")
	files := []fileEntry{{"lib/core/widgets/state_widgets.dart", templates.StateWidgetsDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] State widgets applied successfully!")
	return nil
}

func ApplyDebouncer(projectPath string) error {
	fmt.Println("    [+] Applying debouncer utility...")
	files := []fileEntry{{"lib/core/utils/debouncer.dart", templates.DebouncerDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Debouncer applied successfully!")
	return nil
}

func ApplyFormValidator(projectPath string) error {
	fmt.Println("    [+] Applying form validator mixin...")
	files := []fileEntry{{"lib/core/utils/form_validator.dart", templates.FormValidatorDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Form validator applied successfully!")
	return nil
}

func ApplyApiCacheService(projectPath string) error {
	fmt.Println("    [+] Applying API cache service...")
	files := []fileEntry{{"lib/core/services/api_cache_service.dart", templates.ApiCacheServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] API cache applied successfully!")
	return nil
}

func ApplyDeepLinkService(projectPath string) error {
	fmt.Println("    [+] Applying deep link service...")
	files := []fileEntry{{"lib/core/services/deep_link_service.dart", templates.DeepLinkServiceDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Deep link service applied successfully!")
	return nil
}

func ApplySplashScreen(projectPath string) error {
	fmt.Println("    [+] Applying splash screen...")
	if err := createDir(filepath.Join(projectPath, "lib/core/screens")); err != nil {
		return fmt.Errorf("failed to create screens dir: %w", err)
	}
	fmt.Println("    [+] Created: lib/core/screens")
	files := []fileEntry{{"lib/core/screens/splash_screen.dart", templates.SplashScreenDart}}
	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}
	fmt.Println()
	fmt.Println("    [OK] Splash screen applied successfully!")
	return nil
}

func injectAuthInterceptor(projectPath string) error {
	path := filepath.Join(projectPath, "lib/core/network/dio_client.dart")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read dio_client.dart: %w", err)
	}
	content := string(data)

	if !strings.Contains(content, "auth_service.dart") {
		content = strings.Replace(
			content,
			"import '../services/logger_service.dart';",
			"import '../services/logger_service.dart';\nimport '../auth/auth_service.dart';\nimport 'auth_interceptor.dart';",
			1,
		)
	}

	if !strings.Contains(content, "AuthInterceptor") {
		content = strings.Replace(
			content,
			"  return dio;",
			"  final auth = ref.read(authProvider.notifier);\n  dio.interceptors.add(AuthInterceptor(auth));\n\n  return dio;",
			1,
		)
	}

	return os.WriteFile(path, []byte(content), 0644)
}

func ApplyAuthService(projectPath string) error {
	fmt.Println("    [+] Applying auth service + token interceptor...")

	if err := createDir(filepath.Join(projectPath, "lib/core/auth")); err != nil {
		return fmt.Errorf("failed to create auth dir: %w", err)
	}
	fmt.Println("    [+] Created: lib/core/auth")

	files := []fileEntry{
		{"lib/core/auth/auth_service.dart", templates.AuthServiceDart},
		{"lib/core/network/auth_interceptor.dart", templates.AuthInterceptorDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	if err := injectAuthInterceptor(projectPath); err != nil {
		return fmt.Errorf("failed to inject auth interceptor: %w", err)
	}
	fmt.Println("    [+] Updated: lib/core/network/dio_client.dart (auth interceptor)")

	fmt.Println()
	fmt.Println("    [OK] Auth service applied successfully!")
	fmt.Println("    Watch: ref.watch(authProvider).isAuthenticated")
	fmt.Println("    Login: await auth.setTokens(accessToken, refreshToken)")
	return nil
}

func CreateArchitecture(projectPath, projectName string) error {
	fmt.Println("    [+] Creating enterprise architecture...")

	dirs := []string{
		"lib/app/router",
		"lib/app/theme",
		"lib/core/config",
		"lib/core/network/interceptors",
		"lib/core/storage",
		"lib/core/services",
		"lib/core/widgets",
		"lib/core/utils",
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(projectPath, dir)
		if err := createDir(fullPath); err != nil {
			return fmt.Errorf("failed to create %s: %w", dir, err)
		}
		fmt.Printf("    [+] Created: %s\n", dir)
	}

	files := []fileEntry{
		{"lib/main.dart", templates.MainDart},
		{"lib/app/app.dart", templates.AppDart},
		{"lib/app/app_router.dart", templates.AppRouterDart},
		{"lib/app/theme/app_theme.dart", templates.AppThemeDart},
		{"lib/core/config/app_config.dart", templates.AppConfigDart},
		{"lib/core/network/dio_client.dart", templates.DioClientDart},
		{"lib/core/services/logger_service.dart", templates.LoggerServiceDart},
		{"lib/core/storage/local_storage_service.dart", templates.LocalStorageDart},
		{"lib/core/utils/validators.dart", templates.ValidatorsDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	testContent := strings.ReplaceAll(
		templates.WidgetTestDart,
		"{{project_name}}",
		projectName,
	)
	testPath := filepath.Join(projectPath, "test/widget_test.dart")
	if err := writeFile(testPath, testContent); err != nil {
		return fmt.Errorf("failed to write test file: %w", err)
	}
	fmt.Printf("    [+] Updated: test/widget_test.dart\n")

	rulesContent := templates.CursorRules
	rulesPath := filepath.Join(projectPath, ".cursorrules")
	if err := writeFile(rulesPath, rulesContent); err != nil {
		return fmt.Errorf("failed to write .cursorrules: %w", err)
	}
	fmt.Printf("    [+] Written: .cursorrules\n")

	archPath := filepath.Join(projectPath, "ARCHITECTURE.md")
	if err := writeFile(archPath, rulesContent); err != nil {
		return fmt.Errorf("failed to write ARCHITECTURE.md: %w", err)
	}
	fmt.Printf("    [+] Written: ARCHITECTURE.md\n")

	fmt.Println()
	fmt.Println("    [OK] Architecture applied successfully!")
	return nil
}

func CreateFeature(projectPath, featureName string) error {
	className := toPascalCase(featureName)
	fmt.Printf("    [+] Creating feature '%s' (%s)...\n", featureName, className)

	baseDir := filepath.Join("lib/features", featureName)
	dirs := []string{
		filepath.Join(baseDir, "models"),
		filepath.Join(baseDir, "repositories"),
		filepath.Join(baseDir, "providers"),
		filepath.Join(baseDir, "screens"),
		filepath.Join(baseDir, "widgets"),
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(projectPath, dir)
		if err := createDir(fullPath); err != nil {
			return fmt.Errorf("failed to create %s: %w", dir, err)
		}
		fmt.Printf("    [+] Created: %s\n", dir)
	}

	fmt.Printf("    [OK] Feature '%s' created successfully!\n", featureName)
	return nil
}

func injectL10nIntoPubspec(projectPath string) error {
	path := filepath.Join(projectPath, "pubspec.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read pubspec.yaml: %w", err)
	}
	content := string(data)

	content = strings.ReplaceAll(content, "\r\n", "\n")

	if !strings.Contains(content, "flutter_localizations:") {
		content = strings.Replace(
			content,
			"  sdk: flutter\n",
			"  sdk: flutter\n  flutter_localizations:\n    sdk: flutter\n",
			1,
		)
	}

	if !strings.Contains(content, "generate: true") {
		lines := strings.Split(content, "\n")
		// find the LAST flutter: line (the one in the flutter section, not under dependencies:)
		lastIdx := -1
		for i, line := range lines {
			if strings.TrimSpace(line) == "flutter:" {
				lastIdx = i
			}
		}
		if lastIdx >= 0 {
			var result []string
			for i, line := range lines {
				result = append(result, line)
				if i == lastIdx {
					result = append(result, "  generate: true")
				}
			}
			content = strings.Join(result, "\n")
		}
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write pubspec.yaml: %w", err)
	}
	return nil
}

func ApplyFlavors(projectPath, devUrl, stagingUrl, prodUrl string) error {
	fmt.Println("    [+] Configuring flavors (Development/Staging/Production)...")

	configPath := filepath.Join(projectPath, "lib/core/config/app_config.dart")
	configContent, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read app_config.dart: %w", err)
	}

	content := string(configContent)
	content = strings.ReplaceAll(content, "{{devUrl}}", devUrl)
	content = strings.ReplaceAll(content, "{{stagingUrl}}", stagingUrl)
	content = strings.ReplaceAll(content, "{{prodUrl}}", prodUrl)

	if err := writeFile(configPath, content); err != nil {
		return fmt.Errorf("failed to update app_config.dart: %w", err)
	}
	fmt.Println("    [+] Updated: lib/core/config/app_config.dart (flavor-aware)")

	entries := []fileEntry{
		{"lib/main_development.dart", templates.MainDevelopmentDart},
		{"lib/main_staging.dart", templates.MainStagingDart},
		{"lib/main_production.dart", templates.MainProductionDart},
	}

	for _, f := range entries {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	fmt.Println()
	fmt.Println("    [OK] Flavors configured successfully!")
	fmt.Println("    Run with: flutter run --dart-define=FLAVOR=production -t lib/main_production.dart")
	return nil
}

func DetectFlavors(projectPath string) []string {
	var flavors []string
	for _, name := range []string{"development", "staging", "production"} {
		path := filepath.Join(projectPath, "lib", fmt.Sprintf("main_%s.dart", name))
		if _, err := os.Stat(path); err == nil {
			flavors = append(flavors, name)
		}
	}
	return flavors
}

func injectThemeProvider(projectPath string) error {
	path := filepath.Join(projectPath, "lib/app/app.dart")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read app.dart: %w", err)
	}
	content := string(data)

	if !strings.Contains(content, "theme_provider.dart") {
		content = strings.Replace(
			content,
			"import '../core/services/logger_service.dart';",
			"import '../core/services/logger_service.dart';\nimport '../core/theme/theme_provider.dart';",
			1,
		)
	}

	if !strings.Contains(content, "ref.watch(themeModeProvider)") {
		content = strings.Replace(
			content,
			"themeMode: ThemeMode.system,",
			"themeMode: ref.watch(themeModeProvider),",
			1,
		)
	}

	return os.WriteFile(path, []byte(content), 0644)
}

func ApplyDarkMode(projectPath string) error {
	fmt.Println("    [+] Applying dark mode...")

	dirs := []string{"lib/core/theme"}
	for _, dir := range dirs {
		if err := createDir(filepath.Join(projectPath, dir)); err != nil {
			return fmt.Errorf("failed to create %s: %w", dir, err)
		}
		fmt.Printf("    [+] Created: %s\n", dir)
	}

	writeFile(filepath.Join(projectPath, "lib/core/theme/theme_provider.dart"), templates.ThemeProviderDart)
	fmt.Println("    [+] Written: lib/core/theme/theme_provider.dart")

	if err := injectThemeProvider(projectPath); err != nil {
		return fmt.Errorf("failed to update app.dart: %w", err)
	}
	fmt.Println("    [+] Updated: lib/app/app.dart (themeMode provider)")

	fmt.Println()
	fmt.Println("    [OK] Dark mode applied successfully!")
	fmt.Println("    Use: ref.read(themeModeProvider.notifier).toggle()")
	return nil
}

func ApplyPermissionsFramework(projectPath string) error {
	fmt.Println("    [+] Applying permissions framework...")

	dirs := []string{"lib/core/permissions"}
	for _, dir := range dirs {
		if err := createDir(filepath.Join(projectPath, dir)); err != nil {
			return fmt.Errorf("failed to create %s: %w", dir, err)
		}
		fmt.Printf("    [+] Created: %s\n", dir)
	}

	files := []fileEntry{
		{"lib/core/permissions/permission_manager.dart", templates.PermissionManagerDart},
		{"lib/core/permissions/permission_provider.dart", templates.PermissionProviderDart},
		{"lib/core/permissions/permission_screen.dart", templates.PermissionScreenDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	fmt.Println()
	fmt.Println("    [OK] Permissions framework applied successfully!")
	fmt.Println("    Add 'permission_handler' to pubspec.yaml")
	fmt.Println("    Usage: Navigator.push(context, PermissionScreen(onComplete: () => Navigator.pop(context)))")
	return nil
}

func ApplySecretStorage(projectPath string) error {
	fmt.Println("    [+] Applying secret storage...")

	files := []fileEntry{
		{"lib/core/storage/secret_storage_service.dart", templates.SecretStorageDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	fmt.Println()
	fmt.Println("    [OK] Secret storage applied successfully!")
	fmt.Println("    Use: ref.read(secretStorageProvider).write('key', 'value')")
	return nil
}

func injectRetryInterceptor(projectPath string) error {
	path := filepath.Join(projectPath, "lib/core/network/dio_client.dart")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read dio_client.dart: %w", err)
	}
	content := string(data)

	if !strings.Contains(content, "retry_interceptor.dart") {
		content = strings.Replace(
			content,
			"import '../services/logger_service.dart';",
			"import '../services/logger_service.dart';\nimport 'retry_interceptor.dart';",
			1,
		)
	}

	if !strings.Contains(content, "RetryInterceptor") {
		content = strings.Replace(
			content,
			"  return dio;",
			"  dio.interceptors.add(RetryInterceptor(dio: dio));\n\n  return dio;",
			1,
		)
	}

	return os.WriteFile(path, []byte(content), 0644)
}

func ApplyErrorHandling(projectPath string) error {
	fmt.Println("    [+] Applying error handling...")

	dirs := []string{"lib/core/error", "lib/core/network"}
	for _, dir := range dirs {
		if err := createDir(filepath.Join(projectPath, dir)); err != nil {
			return fmt.Errorf("failed to create %s: %w", dir, err)
		}
		fmt.Printf("    [+] Created: %s\n", dir)
	}

	files := []fileEntry{
		{"lib/core/error/app_error.dart", templates.AppErrorDart},
		{"lib/core/error/error_view.dart", templates.ErrorViewDart},
		{"lib/core/network/retry_interceptor.dart", templates.RetryInterceptorDart},
	}

	for _, f := range files {
		fullPath := filepath.Join(projectPath, f.Path)
		if err := writeFile(fullPath, f.Content); err != nil {
			return fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		fmt.Printf("    [+] Written: %s\n", f.Path)
	}

	if err := injectRetryInterceptor(projectPath); err != nil {
		return fmt.Errorf("failed to update dio_client.dart: %w", err)
	}
	fmt.Println("    [+] Updated: lib/core/network/dio_client.dart (retry interceptor)")

	fmt.Println()
	fmt.Println("    [OK] Error handling applied successfully!")
	return nil
}

func ApplySmartFeatures(projectPath string, enableLayout bool, locales []string) error {
	if !enableLayout && len(locales) == 0 {
		return nil
	}

	fmt.Println("    [+] Applying smart features...")

	if len(locales) > 0 {
		l10nDir := filepath.Join(projectPath, "lib/l10n")

		if err := createDir(l10nDir); err != nil {
			return fmt.Errorf("failed to create l10n directory: %w", err)
		}
		fmt.Printf("    [+] Created: lib/l10n\n")

		if err := writeFile(filepath.Join(projectPath, "l10n.yaml"), templates.L10nYaml); err != nil {
			return fmt.Errorf("failed to write l10n.yaml: %w", err)
		}
		fmt.Printf("    [+] Written: l10n.yaml\n")

		for _, locale := range locales {
			arbName := fmt.Sprintf("app_%s.arb", locale)
			if err := writeFile(filepath.Join(l10nDir, arbName), templates.AppArb(locale)); err != nil {
				return fmt.Errorf("failed to write %s: %w", arbName, err)
			}
			fmt.Printf("    [+] Written: lib/l10n/%s\n", arbName)
		}

		appPath := filepath.Join(projectPath, "lib/app/app.dart")
		if err := writeFile(appPath, templates.AppL10nDart(locales)); err != nil {
			return fmt.Errorf("failed to update app.dart with l10n: %w", err)
		}
		fmt.Printf("    [+] Updated: lib/app/app.dart (L10n enabled)\n")

		if err := injectL10nIntoPubspec(projectPath); err != nil {
			return fmt.Errorf("failed to update pubspec.yaml: %w", err)
		}
		fmt.Printf("    [+] Updated: pubspec.yaml (L10n deps + generate)\n")
	}

	if enableLayout {
		layoutPath := filepath.Join(projectPath, "lib/core/widgets/responsive_main_layout.dart")
		if err := writeFile(layoutPath, templates.ResponsiveLayout); err != nil {
			return fmt.Errorf("failed to write responsive_main_layout.dart: %w", err)
		}
		fmt.Printf("    [+] Written: lib/core/widgets/responsive_main_layout.dart\n")
	}

	fmt.Println()
	fmt.Println("    [OK] Smart features applied successfully!")
	return nil
}
