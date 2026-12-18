package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"
)

func ProcessLibraries(clangBin, outDir, extraLibsDir string) {
	AllowAllHeaders := func(string) bool { return true }

	ExceptHeaders := func(s ...string) func(fullpath string) bool {
		return func(fullpath string) bool {
			return !slices.Contains(s, filepath.Base(fullpath))
		}
	}

	OnlyHeaders := func(s ...string) func(fullpath string) bool {
		return func(fullpath string) bool {
			return slices.Contains(s, filepath.Base(fullpath))
		}
	}

	InsertTypedefs()

	headerList := []string{}
	zigIncMap := map[string]string{}
	zigTypesMap := map[string]string{}
	qtstructdefs := make(map[string]struct{})

	arch := archMap[runtime.GOARCH]

	// Define our module configuration
	type moduleConfig struct {
		path        string
		dirs        []string
		allowHeader func(string) bool
		cflags      string
	}

	// Qt 6 modules
	modules := []moduleConfig{
		// Qt 6 Core, GUI, Widgets
		{
			path: "",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtCore",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtGui",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtWidgets",
			},
			allowHeader: func(fullpath string) bool {
				// Block cbor and generate it separately
				fname := filepath.Base(fullpath)
				if strings.HasPrefix(fname, "qcbor") {
					return false
				}
				return Widgets_AllowHeader(fullpath)
			},
			cflags: "--std=c++17 " + pkgConfigCflags("Qt6Widgets"),
		},

		// Qt 6 Bluetooth
		// Depends on Qt Core
		{
			path: "bluetooth",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtBluetooth",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Bluetooth"),
		},

		// Qt 6 CBOR
		// Depends on Qt Core
		{
			path: "cbor",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtCore",
			},
			allowHeader: func(fullpath string) bool {
				// Only include the same json, xml, cbor files excluded above
				fname := filepath.Base(fullpath)
				return strings.HasPrefix(fname, "qcbor")
			},
			cflags: "--std=c++20 " + pkgConfigCflags("Qt6Core"),
		},

		// Qt 6 Designer
		// Depends on Qt Core, GUI, Widgets
		{
			path: "designer",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtDesigner",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Designer"),
		},

		// Qt 6 Location
		// Depends on Qt Core, Positioning
		{
			path: "location",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtLocation",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Location"),
		},

		// Qt 6 Multimedia
		// Depends on Qt Core, GUI, Widgets
		{
			path: "multimedia",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtMultimedia",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtMultimediaWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6MultimediaWidgets"),
		},

		// Qt 6 Network
		// Depends on Qt Core
		{
			path: "network",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtNetwork",
			},
			allowHeader: ExceptHeaders("qtnetwork-config.h"),
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Network"),
		},

		// Qt 6 OpenGL
		// Depends on Qt Core, GUI, Widgets
		{
			path: "opengl",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtOpenGL",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtOpenGLWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6OpenGLWidgets"),
		},

		// Qt 6 PDF
		// Depends on Qt Core, GUI, Widgets
		{
			path: "pdf",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtPdf",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtPdfWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6PdfWidgets"),
		},

		// Qt 6 Positioning
		// Depends on Qt Core
		{
			path: "positioning",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtPositioning",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Positioning"),
		},

		// Qt 6 Print Support
		// Depends on Qt Core, GUI, Widgets
		{
			path: "printsupport",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtPrintSupport",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6PrintSupport"),
		},

		// Qt 6 QML
		// Depends on Qt Core, Network
		{
			path: "qml",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtQml",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Qml"),
		},

		// Qt 6 Quick
		// Depends on Qt Core, GUI, Widgets, OpenGL, QML
		{
			path: "quick",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtQuick",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtQuickControls2",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtQuickWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6QuickControls2"),
		},

		// Qt 6 Spatial Audio
		// Depends on Qt Core, Multimedia
		{
			path: "spatialaudio",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtSpatialAudio",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6SpatialAudio"),
		},

		// Qt 6 SQL
		// Depends on Qt Core
		{
			path: "sql",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtSql",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Sql"),
		},

		// Qt 6 State Machine
		// Depends on Qt Core
		{
			path: "statemachine",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtStateMachine",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6StateMachine"),
		},

		// Qt 6 SVG
		// Depends on Qt Core, GUI, Widgets
		{
			path: "svg",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtSvg",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtSvgWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6SvgWidgets"),
		},

		// Qt 6 TextToSpeech
		// Depends on Qt Core
		{
			path: "texttospeech",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtTextToSpeech",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6TextToSpeech"),
		},

		// Qt 6 UI Plugin
		// Depends on Qt Core, GUI, Widgets
		{
			path: "uiplugin",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtUiPlugin",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6UiPlugin"),
		},

		// Qt 6 UI Tools
		// Depends on Qt Core, GUI, Widgets
		{
			path: "uitools",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtUiTools",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6UiTools"),
		},

		// Qt 6 XML
		// Depends on Qt Core
		{
			path: "xml",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtXml",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Xml"),
		},

		// Qt 6 WebChannel
		// Depends on Qt Core, QML
		{
			path: "webchannel",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtWebChannel",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtWebChannelQuick",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6WebChannel") + pkgConfigCflags("Qt6WebChannelQuick"),
		},

		// Qt 6 WebEngine
		// Depends on Qt Core, GUI, Widgets, QML, Quick
		{
			path: "webengine",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtWebEngineCore",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtWebEngineQuick",
				"/usr/include/" + arch + "-linux-gnu/qt6/QtWebEngineWidgets",
			},
			allowHeader: ExceptHeaders("qtwebenginewidgets-config.h"),
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6WebEngineQuick") + pkgConfigCflags("Qt6WebEngineWidgets"),
		},

		// Qt 6 WebSockets
		// Depends on Qt Core
		{
			path: "websockets",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtWebSockets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6WebSockets"),
		},

		// extras-qtprivate

		// Qt 6 Private
		// Depends on Qt Core
		{
			path: "extras-qtprivate",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtCore/6.8.2/QtCore/private",
			},
			allowHeader: OnlyHeaders("qmetaobjectbuilder_p.h"),
			cflags: "--std=c++17 -I/usr/include/" + arch + "-linux-gnu/qt6/QtCore/6.8.2" +
				" -I/usr/include/" + arch + "-linux-gnu/qt6/QtCore/6.8.2/QtCore " + pkgConfigCflags("Qt6Core"),
		},

		// extras

		// KArchive
		// Depends on Qt Core
		{
			path: "extras-karchive",
			dirs: []string{
				"/usr/include/KF6/KArchive",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KArchive " + pkgConfigCflags("Qt6Core"),
		},

		// Attica
		// Depends on Qt Core, Network
		{
			path: "extras-attica",
			dirs: []string{
				"/usr/include/KF6/Attica",
				"/usr/include/KF6/Attica/attica",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/Attica -I/usr/include/KF6/Attica/Attica -I/usr/include/KF6/Attica/attica " + pkgConfigCflags("Qt6Network"),
		},

		// KCodecs
		// Depends on Qt Core
		{
			path: "extras-kcodecs",
			dirs: []string{
				"/usr/include/KF6/KCodecs",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KCodecs " + pkgConfigCflags("Qt6Core"),
		},

		// kColorPicker
		// Depends on Qt Core, GUI, Widgets
		{
			path: "extras-kcolorpicker",
			dirs: []string{
				"/usr/include/kColorPicker-Qt6/kColorPicker",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/kColorPicker-Qt6 -I/usr/include/kColorPicker-Qt6/kColorPicker " + pkgConfigCflags("Qt6Widgets"),
		},

		// KCompletion
		// Depends on Qt Core, GUI, Widgets
		{
			path: "extras-kcompletion",
			dirs: []string{
				"/usr/include/KF6/KCompletion",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KCompletion " + pkgConfigCflags("Qt6Widgets"),
		},

		// KConfig
		// Depends on Qt Core, GUI, Widgets, QML
		{
			path: "extras-kconfig",
			dirs: []string{
				"/usr/include/KF6/KConfig",
				"/usr/include/KF6/KConfigCore",
				"/usr/include/KF6/KConfigGui",
				"/usr/include/KF6/KConfigQml",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore -I/usr/include/KF6/KConfigGui -I/usr/include/KF6/KConfigQml " + pkgConfigCflags("Qt6Qml"),
		},

		// KCoreAddons
		// Depends on Qt Core
		{
			path: "extras-kcoreaddons",
			dirs: []string{
				"/usr/include/KF6/KCoreAddons",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KCoreAddons " + pkgConfigCflags("Qt6Core"),
		},

		// KCrash
		// Depends on Qt Core
		{
			path: "extras-kcrash",
			dirs: []string{
				"/usr/include/KF6/KCrash",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KCrash -I/usr/include/KF6/KCoreAddons " + pkgConfigCflags("Qt6Core"),
		},

		// KFileMetaData
		// Depends on Qt Core
		{
			path: "extras-kfilemetadata",
			dirs: []string{
				"/usr/include/KF6/KFileMetaData",
				"/usr/include/KF6/KFileMetaData/kfilemetadata",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KFileMetaData -I/usr/include/KF6/KFileMetaData/KFileMetaData -I/usr/include/KF6/KFileMetaData/kfilemetadata " + pkgConfigCflags("Qt6Core"),
		},

		// KGuiAddons
		// Depends on Qt Core, GUI, KCoreAddons
		{
			path: "extras-kguiaddons",
			dirs: []string{
				"/usr/include/KF6/KGuiAddons",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KGuiAddons -I/usr/include/KF6/KCoreAddons " + pkgConfigCflags("Qt6Gui"),
		},

		// KI18n
		// Depends on Qt Core, QML
		{
			path: "extras-ki18n",
			dirs: []string{
				"/usr/include/KF6/KI18n",
				"/usr/include/KF6/KI18nLocaleData",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KI18n -I/usr/include/KF6/KI18nLocaleData " + pkgConfigCflags("Qt6Qml"),
		},

		// KIdleTime
		// Depends on Qt Core
		{
			path: "extras-kidletime",
			dirs: []string{
				"/usr/include/KF6/KIdleTime",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KIdleTime " + pkgConfigCflags("Qt6Core"),
		},

		// kImageAnnotator
		// Depends on Qt Core, GUI, Widgets
		{
			path: "extras-kimageannotator",
			dirs: []string{
				"/usr/include/kImageAnnotator-Qt6/kImageAnnotator",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/kImageAnnotator-Qt6 -I/usr/include/kImageAnnotator-Qt6/kImageAnnotator " + pkgConfigCflags("Qt6Widgets"),
		},

		// Kirigami & Kirigami Addons
		// Depends on Qt Core, GUI, QML, Quick, KConfigGui
		{
			path: "extras-kirigami",
			dirs: []string{
				"/usr/include/KF6/Kirigami/Platform",
				"/usr/include/KirigamiAddonsStatefulApp",
			},
			allowHeader: AllowAllHeaders,
			cflags: "--std=c++17 -I/usr/include/KF6/Kirigami/Platform -I/usr/include/KirigamiAddonsStatefulApp" +
				" -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigGui " + pkgConfigCflags("Qt6Quick"),
		},

		// KItemModels
		// Depends on Qt Core
		{
			path: "extras-kitemmodels",
			dirs: []string{
				"/usr/include/KF6/KItemModels",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KItemModels " + pkgConfigCflags("Qt6Core"),
		},

		// KItemViews
		// Depends on Qt Core, GUI, Widgets
		{
			path: "extras-kitemviews",
			dirs: []string{
				"/usr/include/KF6/KItemViews",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KItemViews " + pkgConfigCflags("Qt6Widgets"),
		},

		// KJobWidgets
		// Depends on Qt Core, KCoreAddons
		{
			path: "extras-kjobwidgets",
			dirs: []string{
				"/usr/include/KF6/KJobWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KJobWidgets -I/usr/include/KF6/KCoreAddons " + pkgConfigCflags("Qt6Core"),
		},

		// KNewStuff
		// Depends on Qt Core, GUI, Widgets, Attica
		{
			path: "extras-knewstuff",
			dirs: []string{
				"/usr/include/KF6/KNewStuff",
				"/usr/include/KF6/KNewStuffCore/KNSCore",
				"/usr/include/KF6/KNewStuffWidgets/KNSWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags: "--std=c++17 -I/usr/include/KF6/KNewStuff -I/usr/include/KF6/KNewStuffCore -I/usr/include/KF6/KNewStuffCore/KNSCore -I/usr/include/KF6/KNewStuffWidgets" +
				" -I/usr/include/KF6/KNewStuffWidgets/KNSWidgets -I/usr/include/KF6/Attica -I/usr/include/KF6/Attica/Attica -I/usr/include/KF6/Attica/attica " + pkgConfigCflags("Qt6Widgets"),
		},

		// KPlotting
		// Depends on Qt Core, GUI, Widgets
		{
			path: "extras-kplotting",
			dirs: []string{
				"/usr/include/KF6/KPlotting",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KPlotting " + pkgConfigCflags("Qt6Widgets"),
		},

		// KService
		// Depends on Qt Core
		{
			path: "extras-kservice",
			dirs: []string{
				"/usr/include/KF6/KService",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KService " + pkgConfigCflags("Qt6Core"),
		},

		// Solid
		// Depends on Qt Core
		{
			path: "extras-solid",
			dirs: []string{
				"/usr/include/KF6/Solid",
				"/usr/include/KF6/Solid/solid",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/Solid " + pkgConfigCflags("Qt6Core"),
		},

		// Sonnet
		// Depends on Qt Core, GUI, Widgets
		{
			path: "extras-sonnet",
			dirs: []string{
				"/usr/include/KF6/Sonnet",
				"/usr/include/KF6/SonnetCore/sonnet",
				"/usr/include/KF6/SonnetUi/sonnet",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/Sonnet " + pkgConfigCflags("Qt6Widgets"),
		},

		// KStatusNotifierItem
		// Depends on Qt Core, GUI, Widgets
		{
			path: "extras-kstatusnotifieritem",
			dirs: []string{
				"/usr/include/KF6/KStatusNotifierItem",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KStatusNotifierItem " + pkgConfigCflags("Qt6Widgets"),
		},

		// KSvg
		// Depends on Qt Core, GUI, KConfig
		{
			path: "extras-ksvg",
			dirs: []string{
				"/usr/include/KF6/KSvg",
				"/usr/include/KF6/KSvg/ksvg",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KSvg -I/usr/include/KF6/KSvg/ksvg -I/usr/include/KF6/KSvg/KSvg -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore " + pkgConfigCflags("Qt6Gui"),
		},

		// KSyntaxHighlighting
		// Depends on Qt Core, GUI
		{
			path: "extras-ksyntaxhighlighting",
			dirs: []string{
				"/usr/include/KF6/KSyntaxHighlighting",
				"/usr/include/KF6/KSyntaxHighlighting/KSyntaxHighlighting",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KSyntaxHighlighting -I/usr/include/KF6/KSyntaxHighlighting/KSyntaxHighlighting " + pkgConfigCflags("Qt6Gui"),
		},

		// KTextWidgets
		// Depends on Qt Core, GUI, Widgets, KCompletion, KConfig, KI18n, Sonnet
		{
			path: "extras-ktextwidgets",
			dirs: []string{
				"/usr/include/KF6/KTextWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KTextWidgets -I/usr/include/KF6/KI18n -I/usr/include/KF6/Sonnet -I/usr/include/KF6/SonnetUi " + pkgConfigCflags("Qt6Widgets"),
		},

		// KUnitConversion
		// Depends on Qt Core
		{
			path: "extras-kunitconversion",
			dirs: []string{
				"/usr/include/KF6/KUnitConversion",
				"/usr/include/KF6/KUnitConversion/kunitconversion",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KUnitConversion -I/usr/include/KF6/KUnitConversion/kunitconversion " + pkgConfigCflags("Qt6Core"),
		},

		// KWidgetsAddons
		// Depends on Qt Core, GUI, Widgets, KConfig
		{
			path: "extras-kwidgetsaddons",
			dirs: []string{
				"/usr/include/KF6/KWidgetsAddons",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KWidgetsAddons " + pkgConfigCflags("Qt6Widgets"),
		},

		// KColorScheme
		// Depends on Qt Core, GUI, KConfig, KWidgetsAddons
		{
			path: "extras-kcolorscheme",
			dirs: []string{
				"/usr/include/KF6/KColorScheme",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KColorScheme -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore " + pkgConfigCflags("Qt6Gui"),
		},

		// KConfigWidgets
		// Depends on Qt Core, GUI, Widgets, KConfig, KGuiAddons, KWidgetsAddons
		{
			path: "extras-kconfigwidgets",
			dirs: []string{
				"/usr/include/KF6/KConfigWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags: "--std=c++17 -I/usr/include/KF6/KConfigWidgets -I/usr/include/KF6/KColorScheme -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore" +
				" -I/usr/include/KF6/KConfigGui -I/usr/include/KF6/KGuiAddons -I/usr/include/KF6/KWidgetsAddons " + pkgConfigCflags("Qt6Widgets"),
		},

		// KBookmarks
		// Depends on Qt Core, GUI, Widgets, XML
		{
			path: "extras-kbookmarks",
			dirs: []string{
				"/usr/include/KF6/KBookmarks",
				"/usr/include/KF6/KBookmarksWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KBookmarks -I/usr/include/KF6/KBookmarksWidgets -I/usr/include/KF6/KConfigWidgets -I/usr/include/KF6/KWidgetsAddons " + pkgConfigCflags("Qt6Widgets") + pkgConfigCflags("Qt6Xml"),
		},

		// KNotifications
		// Depends on Qt Core, GUI, KConfig
		{
			path: "extras-knotifications",
			dirs: []string{
				"/usr/include/KF6/KNotifications",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KNotifications -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore -I/usr/include/KF6/KConfigGui " + pkgConfigCflags("Qt6Gui"),
		},

		// KIconThemes
		// Depends on Qt Core, GUI, Widgets, KWidgetsAddons
		{
			path: "extras-kiconthemes",
			dirs: []string{
				"/usr/include/KF6/KIconThemes",
				"/usr/include/KF6/KIconWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KIconThemes -I/usr/include/KF6/KIconWidgets -I/usr/include/KF6/KWidgetsAddons " + pkgConfigCflags("Qt6Widgets") + pkgConfigCflags("Qt6Quick"),
		},

		// KXmlGui
		// Depends on Qt Core, Gui, Widgets, XML, KConfig, KConfigWidgets, KGuiAddons, KWidgetsAddons
		{
			path: "extras-kxmlgui",
			dirs: []string{
				"/usr/include/KF6/KXmlGui",
			},
			allowHeader: AllowAllHeaders,
			cflags: "--std=c++17 -I/usr/include/KF6/KXmlGui -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore -I/usr/include/KF6/KConfigGui" +
				" -I/usr/include/KF6/KConfigWidgets -I/usr/include/KF6/KGuiAddons -I/usr/include/KF6/KWidgetsAddons " + pkgConfigCflags("Qt6Widgets"),
		},

		// Qt 6 QtKeychain
		// Depends on Qt Core
		{
			path: "extras-qtkeychain",
			dirs: []string{
				"/usr/include/qt6keychain",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/qt6keychain " + pkgConfigCflags("Qt6Core"),
		},

		// foss-extras

		// LayerShellQt
		// Depends on Qt Core, Gui
		{
			path: "foss-extras-layershellqt",
			dirs: []string{
				"/usr/include/LayerShellQt",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/LayerShellQt " + pkgConfigCflags("Qt6Gui"),
		},

		// KGlobalAccel
		// Depends on Qt Core, Gui, D-Bus
		{
			path: "foss-extras-kglobalaccel",
			dirs: []string{
				"/usr/include/KF6/KGlobalAccel",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KGlobalAccel " + pkgConfigCflags("Qt6Gui") + pkgConfigCflags("Qt6DBus"),
		},

		// KWindowSystem
		// Depends on Qt Core, GUI, Widgets
		{
			path: "foss-extras-kwindowsystem",
			dirs: []string{
				"/usr/include/KF6/KWindowSystem",
			},
			allowHeader: ExceptHeaders("kx11extras.h"),
			cflags:      "--std=c++17 -I/usr/include/KF6/KWindowSystem " + pkgConfigCflags("Qt6Widgets"),
		},

		// PackageKit-Qt
		// Depends on Qt Core, D-Bus
		{
			path: "foss-extras-packagekitqt",
			dirs: []string{
				"/usr/include/packagekitqt6/PackageKit",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/packagekitqt6/PackageKit " + pkgConfigCflags("Qt6DBus"),
		},

		// posix-extras

		// Qt 6 Accounts
		// Depends on Qt Core, XML
		{
			path: "posix-extras-accounts",
			dirs: []string{
				"/usr/include/accounts-qt6/Accounts",
			},
			allowHeader: ExceptHeaders("manager_p.h", "utils.h"),
			cflags:      "--std=c++17 -I/usr/include/accounts-qt6 -I/usr/include/accounts-qt6/Accounts " + pkgConfigCflags("Qt6Xml"),
		},

		// Qt 6 D-Bus
		// Depends on Qt Core
		{
			path: "posix-extras-dbus",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtDBus",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6DBus"),
		},

		// Qt 6 SignOn
		// Depends on Qt Core
		{
			path: "posix-extras-signon",
			dirs: []string{
				"/usr/include/signon-qt6/SignOn",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/signon-qt6 -I/usr/include/signon-qt6/SignOn " + pkgConfigCflags("Qt6Core"),
		},

		// extras (cont.)

		// KIO
		// Depends on Qt Core, GUI, Widgets, D-Bus, Network, XML, KConfig, KCoreAddons, KWidgetsAddons, KBookmarks, KCompletion, KIconThemes, KItemViews, KJobWidgets, KService, Solid
		{
			path: "extras-kio",
			dirs: []string{
				"/usr/include/KF6/KIO",
				"/usr/include/KF6/KIOCore",
				"/usr/include/KF6/KIOCore/kio",
				"/usr/include/KF6/KIOGui",
				"/usr/include/KF6/KIOGui/kio",
				"/usr/include/KF6/KIOWidgets",
				"/usr/include/KF6/KIOWidgets/kio",
				"/usr/include/KF6/KIOFileWidgets",
			},
			allowHeader: AllowAllHeaders,
			cflags: "--std=c++17 -I/usr/include/KF6/KIO -I/usr/include/KF6/KIOCore -I/usr/include/KF6/KIOCore/kio/KIO -I/usr/include/KF6/KIOGui -I/usr/include/KF6/KIOGui/KIO" +
				" -I/usr/include/KF6/KIOWidgets -I/usr/include/KF6/KIOWidgets/KIO -I/usr/include/KF6/KIOFileWidgets -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore -I/usr/include/KF6/KCoreAddons" +
				" -I/usr/include/KF6/KWidgetsAddons -I/usr/include/KF6/KBookmarks -I/usr/include/KF6/KCompletion -I/usr/include/KF6/KIconThemes -I/usr/include/KF6/KItemViews -I/usr/include/KF6/KJobWidgets" +
				" -I/usr/include/KF6/KService -I/usr/include/KF6/Solid " + pkgConfigCflags("Qt6Widgets") + pkgConfigCflags("Qt6Network") + pkgConfigCflags("Qt6DBus") + pkgConfigCflags("Qt6Xml"),
		},

		// KParts
		// Depends on Qt Core, GUI, Widgets, KCoreAddons, KIO, KXmlGui
		{
			path: "extras-kparts",
			dirs: []string{
				"/usr/include/KF6/KParts",
				"/usr/include/KF6/KParts/kparts",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 -I/usr/include/KF6/KParts -I/usr/include/KF6/KParts/KParts -I/usr/include/KF6/KParts/kparts -I/usr/include/KF6/KCoreAddons -I/usr/include/KF6/KIO -I/usr/include/KF6/KIOCore -I/usr/include/KF6/KXmlGui " + pkgConfigCflags("Qt6Widgets"),
		},

		// KTextEditor
		// Depends on Qt Core, GUI, Widgets, KCompletion, KCoreAddons, KParts, KSyntaxHighlighting, KXmlGui
		{
			path: "extras-ktexteditor",
			dirs: []string{
				"/usr/include/KF6/KTextEditor",
				"/usr/include/KF6/KTextEditor/ktexteditor",
			},
			allowHeader: AllowAllHeaders,
			cflags: "--std=c++17 -I/usr/include/KF6/KTextEditor -I/usr/include/KF6/KTextEditor/KTextEditor -I/usr/include/KF6/KTextEditor/ktexteditor -I/usr/include/KF6/KCompletion" +
				" -I/usr/include/KF6/KCoreAddons -I/usr/include/KF6/KParts -I/usr/include/KF6/KParts/KParts -I/usr/include/KF6/KParts/kparts -I/usr/include/KF6/KSyntaxHighlighting" +
				" -I/usr/include/KF6/KSyntaxHighlighting/KSyntaxHighlighting -I/usr/include/KF6/KXmlGui " + pkgConfigCflags("Qt6Widgets"),
		},

		// posix-restricted

		// QTermWidget
		// Depends on Qt Core, GUI, Widgets
		{
			path: "posix-restricted-qtermwidget",
			dirs: []string{
				"/usr/include/qtermwidget6",
			},
			allowHeader: AllowAllHeaders,
			cflags:      `--std=c++17 -DQ_DECLARE_INTERFACE(x,y)= -DQTermWidgetInterface_iid="lxqt.qtermwidget.QTermWidgetInterface/1.5 ` + pkgConfigCflags("qtermwidget6"),
		},

		// restricted-extras

		// Qt 6 Charts
		// Depends on Qt Core, GUI, Widgets
		{
			path: "restricted-extras-charts",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtCharts",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Charts"),
		},

		// Qt 6 Data Visualization
		// Depends on Qt Core, GUI
		{
			path: "restricted-extras-datavis",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtDataVisualization",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6DataVisualization"),
		},

		// Qt 6 Quick 3D
		// Depends on Qt Core, GUI, Quick
		{
			path: "restricted-extras-quick3d",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtQuick3D",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Quick3D"),
		},

		// Qt 6 Virtual Keyboard
		// Depends on Qt Core, GUI, QML
		{
			path: "restricted-extras-virtualkeyboard",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/QtVirtualKeyboard",
			},
			allowHeader: ExceptHeaders("qvirtualkeyboard_namespace.h"),
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6VirtualKeyboard"),
		},

		// QCustomPlot
		// Depends on Qt Core, GUI, Widgets
		{
			path: "restricted-extras-qcustomplot",
			dirs: []string{
				"/usr/include/",
			},
			allowHeader: OnlyHeaders("qcustomplot.h"),
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6Widgets"),
		},

		// Qt 6 Poppler
		// Depends on Qt Core, GUI
		{
			path: "restricted-extras-poppler",
			dirs: []string{
				"/usr/include/poppler/qt6",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("poppler-qt6") + pkgConfigCflags("Qt6Gui"),
		},

		// Qt 6 QScintilla
		// Depends on Qt Core, GUI, Widgets, Print Support
		{
			path: "restricted-extras-qscintilla",
			dirs: []string{
				"/usr/include/" + arch + "-linux-gnu/qt6/Qsci",
			},
			allowHeader: AllowAllHeaders,
			cflags:      "--std=c++17 " + pkgConfigCflags("Qt6PrintSupport"),
		},

		// KTextAddons
		// Depends on Qt Core, GUI, Widgets, Network, KConfigGui, KSyntaxHighlighting, Sonnet, KWidgetsAddons
		{
			path: "restricted-extras-ktextaddons",
			dirs: []string{
				"/usr/include/KF6/TextAddonsWidgets/textaddonswidgets",
				"/usr/include/KF6/TextAutoCorrectionCore/textautocorrectioncore",
				"/usr/include/KF6/TextAutoCorrectionWidgets/textautocorrectionwidgets",
				"/usr/include/KF6/TextCustomEditor/textcustomeditor",
				"/usr/include/KF6/TextEditTextToSpeech/textedittexttospeech",
				"/usr/include/KF6/TextEmoticonsCore/textemoticonscore",
				"/usr/include/KF6/TextEmoticonsWidgets/textemoticonswidgets",
				"/usr/include/KF6/TextGrammarCheck/textgrammarcheck",
				"/usr/include/KF6/TextTranslator/texttranslator",
				"/usr/include/KF6/TextUtils/textutils",
			},
			allowHeader: AllowAllHeaders,
			cflags: "--std=c++17 -I/usr/include/KF6 -I/usr/include/KF6/TextAddonsWidgets/textaddonswidgets -I/usr/include/KF6/TextAutoCorrectionCore -I/usr/include/KF6/TextAutoCorrectionCore/textautocorrectioncore" +
				" -I/usr/include/KF6/TextAutoCorrectionWidgets/textautocorrectionwidgets -I/usr/include/KF6/TextCustomEditor -I/usr/include/KF6/TextCustomEditor/textcustomeditor" +
				" -I/usr/include/KF6/TextEditTextToSpeech -I/usr/include/KF6/TextEditTextToSpeech/textedittexttospeech -I/usr/include/KF6/TextEmoticonsCore -I/usr/include/KF6/TextEmoticonsCore/textemoticonscore" +
				" -I/usr/include/KF6/TextEmoticonsWidgets/textemoticonswidgets -I/usr/include/KF6/TextGrammarCheck -I/usr/include/KF6/TextGrammarCheck/textgrammarcheck -I/usr/include/KF6/TextTranslator" +
				" -I/usr/include/KF6/TextTranslator/texttranslator -I/usr/include/KF6/TextUtils/textutils -I/usr/include/KF6/KConfigGui -I/usr/include/KF6/KConfig -I/usr/include/KF6/KConfigCore -I/usr/include/KF6/KSyntaxHighlighting" +
				" -I/usr/include/KF6/SonnetUi -I/usr/include/KF6/Sonnet -I/usr/include/KF6/KWidgetsAddons " + pkgConfigCflags("Qt6Widgets") + pkgConfigCflags("Qt6Network"),
		},
	}

	startTime := time.Now()

	log.Printf("Starting at %s", startTime.Format(time.RFC1123Z))

	// PASS 1: Gather all types across all modules
	for i := range modules {
		gatherTypes(
			modules[i].path,
			modules[i].dirs,
			modules[i].allowHeader,
			clangBin,
			modules[i].cflags,
		)
	}

	var allBatches []*FormatBatch

	// PASS 2: Generate bindings with complete type information
	for i := range modules {
		batch := generate(
			modules[i].path,
			modules[i].dirs,
			modules[i].allowHeader,
			outDir,
			&headerList,
			zigIncMap,
			zigTypesMap,
			qtstructdefs,
		)
		allBatches = append(allBatches, batch)
	}

	log.Printf("\nFinished processing all modules in %s", time.Since(startTime).String())

	startFormattingTime := time.Now()

	for i := range allBatches {
		if err := processFormatBatch(allBatches[i]); err != nil {
			panic(err)
		}
	}

	log.Printf("Finished formatting all batches in %s", time.Since(startFormattingTime).String())
	log.Printf("Finished total execution in %s\n", time.Since(startTime).String())

	// Post-processing to generate auxiliary files
	structdefs := make([]string, 0, len(qtstructdefs))
	for k := range qtstructdefs {
		structdefs = append(structdefs, "pub const "+k+" = "+maybePlatformRestriction(k)+"?*C."+k+";")
	}
	sort.Strings(structdefs)

	var builder strings.Builder
	builder.Grow(len(structdefs) * 64)
	builder.WriteString("// THIS FILE IS AUTOMATICALLY GENERATED\n\n" +
		`const builtin = @import("builtin");` +
		`const C = @import("qt6c");` +
		"\n\n/// This data structure correlates to QList<>\n" +
		"\npub const libqt_list = C.libqt_list;" +
		"\n/// This data structure correlates to QHash<>, QMap<>, QMultiHash<>, and QMultiMap<>\n" +
		"\npub const libqt_map = C.libqt_map;" +
		"\n/// This data structure correlates to QPair<>\n" +
		"\npub const libqt_pair = C.libqt_pair;" +
		"\n/// This data structure correlates to QString, QByteArray, and similar types\n" +
		"\npub const libqt_string = C.libqt_string;\n\n")

	for i := range structdefs {
		builder.WriteString(structdefs[i] + "\n")
	}

	zigCLibPath := filepath.Join(outDir, "src", "libqtc.zig")
	err := os.WriteFile(zigCLibPath, []byte(builder.String()), 0644)
	if err != nil {
		panic(err)
	}

	builder.Reset()
	builder.WriteString("// THIS FILE IS AUTOMATICALLY GENERATED\n\n" +
		"#pragma once\n" +
		"#ifndef LIBQT6C_H\n" +
		"#define LIBQT6C_H\n\n" +
		`#include "qtlibc.h"` + "\n" +
		`#include "dispatch/libdispatch.h"` + "\n" +
		`#include "threading/libqt6zigthreading.h"` + "\n")
	for i := range headerList {
		builder.WriteString(`#include "` + headerList[i] + `"` + "\n")
	}
	builder.WriteString("\n#endif\n")

	err = os.WriteFile(filepath.Join(outDir, "src", "libqt6c.h"), []byte(builder.String()), 0644)
	if err != nil {
		panic(err)
	}

	includeHeader := filepath.Join(outDir, "include", "libqt6c.h")
	err = os.MkdirAll(filepath.Dir(includeHeader), 0755)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(includeHeader, []byte(builder.String()), 0644)
	if err != nil {
		panic(err)
	}

	qtLibHeader := filepath.Join(outDir, "src", "qtlibc.h")
	includeQtLibHeader := filepath.Join(outDir, "include", "qtlibc.h")
	qtHeaderFile, err := os.ReadFile(qtLibHeader)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(includeQtLibHeader, qtHeaderFile, 0644)
	if err != nil {
		panic(err)
	}

	builder.Reset()
	zigIncList := []string{
		`pub const main_thread = @import("dispatch/libdispatch.zig").main_thread;`,
		`pub const dispatch = @import("dispatch/libdispatch.zig").dispatch;`,
		`pub const threading = @import("threading/libqt6zigthreading.zig").Threading;`,
	}
	for _, v := range zigIncMap {
		zigIncList = append(zigIncList, v)
	}
	sort.Strings(zigIncList)
	zigDocs := `//! # Qt 6 for Zig
	//!
	//! ## Introduction
	//!
	//! This library provides Qt 6 bindings and wrappers for Zig. This online
	//! documentation is meant to simplify browsing the user-facing API for
	//! Zig, augmenting the official Qt documentation as well as auxiliary
	//! libraries that provide online documentation. The goal of this library
	//! is to facilitate single-language, cross-platform native desktop
	//! application development.
	//!
	//! This online documentation also includes third-party libraries in the Qt
	//! ecosystem such as [QCustomPlot](https://www.qcustomplot.com), [QScintilla](https://riverbankcomputing.com/software/qscintilla),
	//! various [KDE Frameworks](https://develop.kde.org/products/frameworks/), and others.
	//!
	//! For the [library tooling](https://github.com/rcalixte/libqt6zig?tab=readme-ov-file#tools), the documentation for each tool
	//! is available next to the tool's source code.
	//!
	//! ## Getting Started
	//!
	//! The main library documentation is outlined in the
	//! [table of contents](https://github.com/rcalixte/libqt6zig?tab=readme-ov-file#table-of-contents).
	//!
	//! Full Widget-based examples are available in the [examples](https://github.com/rcalixte/libqt6zig-examples) repository. An
	//! [overview of the examples](https://github.com/rcalixte/libqt6zig-examples/blob/master/OVERVIEW.md) is also available
	//! for a simpler/quicker glance. There are also [QML-based examples](https://github.com/rcalixte/libqt6zig-examples-qml) with a
	//! similar [overview](https://github.com/rcalixte/libqt6zig-examples-qml/blob/master/OVERVIEW.md) available.
	//!
	//! There is also a [demo application](https://github.com/rcalixte/libqt6zig-demo) that demonstrates the use of the library
	//! with a simpler build system than the examples, while also demonstrating a
	//! more realistic use of the library for a single application. The demo also
	//! includes exercises designed to help developers onboard to the library.
`
	zigDefs := "\n// THIS FILE IS AUTOMATICALLY GENERATED\n\n" +
		"/// The C namespace exports C ABI types and container structs." +
		"\n/// The structs are exported for use in specific callbacks when needed." +
		"\n/// Otherwise, they should not need to be used.\n" +
		`pub const C = @import("qt6zig");` + "\n" +
		`const std = @import("std");` + "\n" +
		`const builtin = @import("builtin");`

	builder.WriteString("\n\n/// These are collection types that are used in the Zig API of the library.\n" +
		"/// They are added here for convenience.\n" +
		"pub const types = struct {\n")

	zigTypesList := make([]string, 0, len(zigTypesMap))
	for k, v := range zigTypesMap {
		zigTypesList = append(zigTypesList, k+"="+v)
	}
	sort.Strings(zigTypesList)
	for i := range zigTypesList {
		builder.WriteString("pub const " + zigTypesList[i] + ";\n")
	}
	builder.WriteString("};\n\n")

	zigInit := `

/// A convenience function that takes a std.process.Args parameter
/// and returns a mutable slice that can be passed as an argument
/// to initialize a Qt application object
pub fn init(gpa: std.mem.Allocator, a: std.process.Args) ![][:0]u8 {
    var argv: std.ArrayList([:0]u8) = .empty;
    defer argv.deinit(gpa);
    errdefer for (argv.items) |arg| gpa.free(arg);
    try argv.ensureTotalCapacityPrecise(gpa, a.vector.len);

    var args = try a.iterateAllocator(gpa);
    defer args.deinit();

    while (args.next()) |arg|
        argv.appendAssumeCapacity(try gpa.dupeSentinel(u8, arg, 0));

    return try argv.toOwnedSlice(gpa);
}

/// A convenience function for freeing a slice created using ` + "`init`" + `
pub fn deinit(gpa: std.mem.Allocator, argv: [][:0]u8) void {
    for (argv) |arg| gpa.free(arg);
    gpa.free(argv);
}`

	zigDefs = zigDocs + zigDefs + builder.String() + strings.Join(zigIncList, "\n") + zigInit
	zigQtPath := filepath.Join(outDir, "src", "libqt6.zig")
	err = os.WriteFile(zigQtPath, []byte(zigDefs), 0644)
	if err != nil {
		panic(err)
	}

	zigCLibIncludePath := filepath.Join(outDir, "include", "libqtc.zig")
	zigQtIncludePath := filepath.Join(outDir, "include", "libqt6.zig")

	finalBatch := &FormatBatch{
		zigFiles: []string{zigCLibPath, zigQtPath},
		zigCopies: map[string]string{
			zigCLibPath: zigCLibIncludePath,
			zigQtPath:   zigQtIncludePath,
		},
	}

	if err := processFormatBatch(finalBatch); err != nil {
		panic(err)
	}

	dispatchQtLibHeader := filepath.Join(outDir, "src", "dispatch", "libdispatch.h")
	dispatchIncludeQtLibHeader := filepath.Join(outDir, "include", "dispatch", "libdispatch.h")
	dispatchQtHeaderFile, err := os.ReadFile(dispatchQtLibHeader)
	if err != nil {
		panic(err)
	}
	err = os.MkdirAll(filepath.Dir(dispatchIncludeQtLibHeader), 0755)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(dispatchIncludeQtLibHeader, dispatchQtHeaderFile, 0644)
	if err != nil {
		panic(err)
	}

	zigDispatchQtLib := filepath.Join(outDir, "src", "dispatch", "libdispatch.zig")
	zigDispatchIncludeQtLib := filepath.Join(outDir, "include", "dispatch", "libdispatch.zig")
	zigDispatchQtFile, err := os.ReadFile(zigDispatchQtLib)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(zigDispatchIncludeQtLib, zigDispatchQtFile, 0644)
	if err != nil {
		panic(err)
	}

	threadingQtLibHeader := filepath.Join(outDir, "src", "threading", "libqt6zigthreading.h")
	threadingIncludeQtLibHeader := filepath.Join(outDir, "include", "threading", "libqt6zigthreading.h")
	threadingQtHeaderFile, err := os.ReadFile(threadingQtLibHeader)
	if err != nil {
		panic(err)
	}
	err = os.MkdirAll(filepath.Dir(threadingIncludeQtLibHeader), 0755)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(threadingIncludeQtLibHeader, threadingQtHeaderFile, 0644)
	if err != nil {
		panic(err)
	}

	zigThreadingQtLib := filepath.Join(outDir, "src", "threading", "libqt6zigthreading.zig")
	zigThreadingIncludeQtLib := filepath.Join(outDir, "include", "threading", "libqt6zigthreading.zig")
	zigThreadingQtFile, err := os.ReadFile(zigThreadingQtLib)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(zigThreadingIncludeQtLib, zigThreadingQtFile, 0644)
	if err != nil {
		panic(err)
	}

	builder.Reset()
	builder.WriteString("<!-- This file is automatically generated -->\n\n" +
		"# MANUAL CASTS\n\n" +
		"This is a list of base classes that have <code>as\\<T></code> and potentially <code>from\\<T></code> methods.\n" +
		"These are used to either upcast to a class object type of a secondary parent class or " +
		"downcast to a base class object from the same secondary parent class.\n" +
		"These are required when passing a base or inherited class object to a function " +
		"that expects a secondary parent class or when a function returns a secondary parent class object and downcasting is desired.\n" +
		"All types inheriting from these base classes also inherit the casting methods where possible.\n\n" +
		`<table align="center"` +
		"<tr><th>Class</th><th>Direct Inheritance</th><th>Secondary Inheritance(s)</th></tr>\n")
	upcastKeys := []string{}
	for className, classInheritance := range inheritanceMap {
		if len(classInheritance["secondary"]) == 0 {
			continue
		}
		upcastKeys = append(upcastKeys, className)
		sort.Strings(classInheritance["secondary"])
	}
	sort.Strings(upcastKeys)
	for _, className := range upcastKeys {
		classInheritance := inheritanceMap[className]
		if len(classInheritance["secondary"]) == 0 {
			continue
		}
		builder.WriteString("  <tr><td><code>" + className + "</code></td>")
		builder.WriteString("<td><code>" + classInheritance["direct"][0] + "</code></td>")
		builder.WriteString("<td><code>" + strings.Join(classInheritance["secondary"], "</code>, <code>") + "</code></td></tr>\n")
	}
	builder.WriteString("</table>\n")
	err = os.WriteFile(filepath.Join(outDir, "INHERITANCE.md"), []byte(builder.String()), 0644)
	if err != nil {
		panic(err)
	}
}
