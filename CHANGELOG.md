
### 6.8.2 rev96 (18 December 2026)

* Add revamped threading implementation (#191)

### 6.8.2 rev95 (19 November 2026)

* **BREAKING CHANGE:** Fix QByteArray callbacks (#188)
* Unblock QPlatformNativeInterface (#187)

### 6.8.2 rev94 (17 October 2026)

* Add [Qt Data Visualization](https://doc.qt.io/qt-6/qtdatavisualization-index.html) (#186)
* Add Qt Private (#185)

### 6.8.2 rev93 (7 October 2026)

* **BREAKING CHANGE:** Update string projections (#184)

### 6.8.2 rev92 (2 October 2026)

* **BREAKING CHANGE:** Update to Zig 0.17

### 6.8.2 rev91 (2 October 2026)

* **BREAKING CHANGE:** Update for Qt 6.12 (#183)

### 6.8.2 rev90 (1 October 2026)

* Update platform-based workaround and const for manual casts (#182)

### 6.8.2 rev89 (1 October 2026)

* **BREAKING CHANGE:** Refactor subclass and method projections (#181)
* Extend existing library projections (#180)
* Fix pointers to QList types and platform workaround (#179)
* Add [Qt Quick 3D](https://doc.qt.io/qt-6/qtquick3d-index.html) (#178)
* Add pure virtual workaround and extra module paths (#177)
* Apply quirks consistently and unblock additional operators (#176)
* Unblock some platform-specific functionality (#175)
* Reimplement signals and remove brute force workaround (#174)
* Add [Qt Virtual Keyboard](https://doc.qt.io/qt-6/qtvirtualkeyboard-index.html) (#173)
* Add [Kirigami](https://api.kde.org/kirigami-index.html) and [Kirigami Addons](https://api.kde.org/kirigami-addons-index.html) (#172)
* Update various blocks and workarounds (#171)
* Add [Qt Quick](https://doc.qt.io/qt-6/qtquick-index.html) (#170)
* Add [Qt QML](https://doc.qt.io/qt-6/qtqml-index.html) (#169)

### 6.8.2 rev88 (14 September 2026)

* **BREAKING CHANGE:** Project additional free functions and enum typedefs (#168)

### 6.8.2 rev87 (13 September 2026)

* Remove centralized class-based translation methods and add maintainer build option (#166)

### 6.8.2 rev86 (28 August 2026)

* Centralize struct definitions (#163)

### 6.8.2 rev85 (26 August 2026)

* Add comptime upcasting for some inherited types (#162)

### 6.8.2 rev84 (25 August 2026)

* Add initial support for manual casting methods (#161)

### 6.8.2 rev83 (12 August 2026)

* **BREAKING CHANGE:** Remove deprecated functions and deprecate PascalCase API (#158)

### 6.8.2 rev82 (9 August 2026)

* **BREAKING CHANGE:** Detect and project default constructors (#156)

### 6.8.2 rev81 (28 July 2026)

* Revamp header guards and minor tweaks (#155)
* Extend build environment configuration

### 6.8.2 rev80 (23 July 2026)

* Improve cross-platform support

### 6.8.2 rev79 (20 July 2026)

* **BREAKING CHANGE:** Restrict QByteArrayView to native types (#154)
* Fix QPair-related memory leaks in callbacks and refactor QAnyStringView strategy (#153)
* Expand coverage for QSettings enum and refactor primitive QPair bitcasts (#152)
* Remove C pointers and fix panic strings (#151)
* Remove brute force blocks (#150)

### 6.8.2 rev78 (16 June 2026)

* Add build system export and use upstream parameter names when possible (#149)
* Support QProcess on Windows (#148)

### 6.8.2 rev77 (3 June 2026)

* Fix helper method cross-platform support (#146)

### 6.8.2 rev76 (21 May 2026)

* **BREAKING CHANGE:** Unblock additional string types (#145)

### 6.8.2 rev75 (20 May 2026)

* **BREAKING CHANGE:** Fix memory leaks from callback return values (#144)
* Add platform-specific method (#143)

### 6.8.2 rev74 (10 May 2026)

* Add [KTextAddons](https://api.kde.org/legacy/ktextaddons/html/) (#142)

### 6.8.2 rev73 (5 May 2026)

* **BREAKING CHANGE:** Extend projected string types (#141)
* Add initial support for optional values (#139)

### 6.8.2 rev72 (27 April 2026)

* Add [Qt TextToSpeech](https://doc.qt.io/qt-6/qttexttospeech-index.html) (#138)
* Unblock some additional methods (#137)

### 6.8.2 rev71 (21 April 2026)

* Add [KStatusNotifierItem](https://api.kde.org/kstatusnotifieritem-index.html) (#136)

### 6.8.2 rev70 (16 April 2026)

* **MAJOR BREAKING CHANGE:** Support more idiomatic allocators, types, and dot-call syntax (#135)

### 6.8.2 rev69 (15 April 2026)

* **BREAKING CHANGE:** Update to Zig 0.16 (#134)
* Opt for platform-dependent types (#133)

### 6.8.2 rev68 (30 March 2026)

* Add [KUnitConversion](https://api.kde.org/kunitconversion-index.html) (#132)

### 6.8.2 rev67 (14 March 2026)

* Add [Qt Bluetooth](https://doc.qt.io/qt-6/qtbluetooth-index.html) and expand platform support (#131)
* Extend support for function-based parameter types (#129)

### 6.8.2 rev66 (8 March 2026)

* **BREAKING CHANGE:** Remove classes marked for pending deprecation or deletion (#128)
* Remove destructors and optimize conditionals in virtual classes (#127)

### 6.8.2 rev65 (4 March 2026)

* Add [Poppler](https://poppler.freedesktop.org/api/qt6/) (#126)

### 6.8.2 rev64 (28 February 2026)

* **BREAKING CHANGE:** Add initial support for function pointer parameter types (#125)

### 6.8.2 rev63 (24 February 2026)

* **BREAKING CHANGE:** Add initial support for `std::vector` and deprecate QBase/QDelete methods (#123)
* **DEPRECATION NOTICE:** All `QBase`/`QDelete` methods have been deprecated with equivalent `Super`/`Delete` variants respectively

### 6.8.2 rev62 (22 February 2026)
* **BREAKING CHANGES:**
  * Extend supported containers, fix some callback types, and improve container support (#122)
  * Remove header containing deprecated class (#121)
  * Add initial support for smart pointers and update casts (#120)

### 6.8.2 rev61 (18 February 2026)

* Add [Qt State Machine](https://doc.qt.io/qt-6/qtstatemachine-index.html) (#119)

### 6.8.2 rev60 (15 February 2026)

* **BREAKING CHANGE:** Update projections for QAnyStringView, QByteArray, QByteArrayView, and structured data types (#118)

### 6.8.2 rev59 (6 February 2026)

* **BREAKING CHANGE:** Unblock additional pointer types (#115)

### 6.8.2 rev58 (5 February 2026)

* Add [KFileMetaData](https://api.kde.org/kfilemetadata-index.html) (#114)

### 6.8.2 rev57 (4 February 2026)

* **BREAKING CHANGE:** Update some container-based callbacks and extend const correctness (#113)

### 6.8.2 rev56 (2 February 2026)

* Add [Qt WebSockets](https://doc.qt.io/qt-6/qtwebsockets-index.html) (#112)

### 6.8.2 rev55 (1 February 2026)

* **BREAKING CHANGES:**
  * Extend support for receiver methods and add support for `final` keyword projection (#111)
  * Remove additional Qt classes which should not be projected (#110)
  * Project additional overrides for Qt introspection (#109)
  * Project some chrono-based types (#108)

### 6.8.2 rev54 (19 January 2026)

* **BREAKING CHANGES:**
  * Optimize QPair projections for primitive types and extend container implementations (#107)
  * Update blocks and backend parsing logic (#106)
  * Update sentinel types and enums (#105)
  * Block internal Qt classes that should not be projected (#104)

### 6.8.2 rev53 (11 January 2026)

* Add support for QMultiHash and QMultiMap (#103)
* Unblock some previously blocked methods (#102)

### 6.8.2 rev52 (28 December 2025)

* **MAJOR BREAKING CHANGE:** Switch Linux to GNU C++ ABI and fix map/hash implementations (#101)
  * The README contains updated platform-specific system dependencies and steps.
  * The examples and demo contain build system updates and implementation details.

### 6.8.2 rev51 (22 December 2025)

* **BREAKING CHANGE:** Add [Qt Location](https://doc.qt.io/qt-6/qtlocation-index.html) and update some callback return values (#97)

### 6.8.2 rev50 (21 December 2025)

* **BREAKING CHANGE:** Add [Qt Designer](https://doc.qt.io/qt-6/qtdesigner-manual.html), [Qt UI Plugin](https://doc.qt.io/qt-6/qtdesigner-customwidgetplugin-example.html), and [Qt UI Tools](https://doc.qt.io/qt-6/qtuitools-index.html) (#96)

### 6.8.2 rev49 (16 December 2025)

* Add [Qt Positioning](https://doc.qt.io/qt-6/qtpositioning-index.html) (#95)

### 6.8.2 rev48 (14 December 2025)

* Add [KArchive](https://api.kde.org/karchive-index.html) and update double pointers (#94)

### 6.8.2 rev47 (7 December 2025)

* **BREAKING CHANGE:** Update parsing for noexcept, void type pointers, and use consistent constness (#92)
* Unblock QVariantConstPointer and fix void pointer parameters (#91)
* Update documentation comments for consistency and readability (#90)

### 6.8.2 rev46 (30 November 2025)

* Update hyperlink terminology and add documentation generation (#89)

### 6.8.2 rev45 (22 November 2025)

* Add lupdate-zig for improved translation support (#88)
* Centralize class-based translation methods (#87)

### 6.8.2 rev44 (16 November 2025)

* Add [KIdleTime](https://api.kde.org/kidletime-index.html) and update broken types (#86)
* Project QByteArrayView as native types and update platform compatibility (#85)
* Add [SignOn](https://accounts-sso.gitlab.io/) plus various fixes (#84)
* Fix some floating point types, void pointer casts, and calling convention limitations (#83)
* Add [Accounts](https://accounts-sso.gitlab.io/) (#81)

### 6.8.2 rev43 (24 October 2025)

* Minor tweaks and fix (#80)

### 6.8.2 rev42 (18 October 2025)

* Add [PackageKit-Qt](https://github.com/PackageKit/PackageKit-Qt) (#79)

### 6.8.2 rev41 (17 October 2025)

* Unblock methods that return integer values by reference (#78)

### 6.8.2 rev40 (13 October 2025)

* Add [kColorPicker](https://github.com/ksnip/kColorPicker) and [kImageAnnotator](https://github.com/ksnip/kImageAnnotator) (#77)
* Update cross-platform support (#76)

### 6.8.2 rev39 (11 October 2025)

* **BREAKING CHANGE:** Update for Qt 6.10 (#75)
* Unblock additional types that inherit from templates (#74)
* Add [QCustomPlot](https://www.qcustomplot.com/) (#73)

### 6.8.2 rev38 (7 October 2025)

* Add [KCrash](https://api.kde.org/kcrash-index.html), [KItemModels](https://api.kde.org/kitemmodels-index.html), [KSvg](https://api.kde.org/ksvg-index.html), [QtKeychain](https://github.com/frankosterfeld/qtkeychain), and [LayerShellQt](https://invent.kde.org/plasma/layer-shell-qt) (#72)

### 6.8.2 rev37 (3 October 2025)

* Add [KParts](https://api.kde.org/kparts-index.html) and [KTextEditor](https://api.kde.org/ktexteditor-index.html) (#71)

### 6.8.2 rev36 (2 October 2025)

* Add [KSyntaxHighlighting](https://api.kde.org/ksyntaxhighlighting-index.html) (#70)

### 6.8.2 rev35 (28 September 2025)

* uic-zig: Add support for KDE Frameworks (#69)
* Remove additional linker errors (#68)
* Remove additional linker errors (#67)

### 6.8.2 rev34 (27 September 2025)

* Add [Qt OpenGL](https://doc.qt.io/qt-6/qtopengl-index.html) (#66)
* Unblock `QsciScintillaBase::inputMethodQuery` (#65)
* Remove methods causing linker errors (#64)

### 6.8.2 rev33 (22 September 2025)

* **BREAKING CHANGE:** Remove `KGradientSelector::setStops` (#63)
  * This is generating an undefined symbol error when linked during compilation.

### 6.8.2 rev32 (21 September 2025)

* Add [KNewStuff](https://api.kde.org/knewstuff-index.html) and address cross-library duplicate header names (#62)

### 6.8.2 rev31 (19 September 2025)

* Add [Attica](https://api.kde.org/attica-index.html) and support runtime-known function pointers (#61)

### 6.8.2 rev30 (14 September 2025)

* Add [KJobWidgets](https://api.kde.org/kjobwidgets-index.html), [KService](https://api.kde.org/kservice-index.html), [Solid](https://api.kde.org/solid-index.html), [KNotifications](https://api.kde.org/knotifications-index.html), [KWindowSystem](https://api.kde.org/kwindowsystem-index.html), and [KIO](https://api.kde.org/kio-index.html) (#60)

### 6.8.2 rev29 (13 September 2025)

* Update QList-based callbacks (#59)

### 6.8.2 rev28 (10 September 2025)

* Add [KBookmarks](https://api.kde.org/kbookmarks-index.html) (#58)
* Update documentation URLs (#57)
* Fix documentation URLs (#56)

### 6.8.2 rev27 (6 September 2025)

* Add a build option for passing extra paths

### 6.8.2 rev26 (5 September 2025)

* Add [Qt XML](https://doc.qt.io/qt-6/qtxml-index.html), [KGlobalAccel](https://api.kde.org/kglobalaccel-index.html), and [KXmlGui](https://api.kde.org/kxmlgui-index.html) (#54)

### 6.8.2 rev25 (4 September 2025)

* Add [Qt D-Bus](https://doc.qt.io/qt-6/qtdbus-index.html) (#53)

### 6.8.2 rev24 (3 September 2025)

* Add [KIconThemes](https://api.kde.org/kiconthemes-index.html) (#52)

### 6.8.2 rev23 (2 September 2025)

* Add [KTextWidgets](https://api.kde.org/ktextwidgets-index.html) (#51)

### 6.8.2 rev22 (1 September 2025)

* Add [KCompletion](https://api.kde.org/kcompletion-index.html) (#50)

### 6.8.2 rev21 (31 August 2025)

* Add [KPlotting](https://api.kde.org/kplotting-index.html) (#49)

### 6.8.2 rev20 (30 August 2025)

* Add [KColorScheme](https://api.kde.org/kcolorscheme-index.html) and [KConfigWidgets](https://api.kde.org/kconfigwidgets-index.html) (#45)

### 6.8.2 rev19 (29 August 2025)

* **BREAKING CHANGE:** Use more precise flag types and fix enum imports (#44)

### 6.8.2 rev18 (29 August 2025)

* **BREAKING CHANGE:** Update to Zig 0.15
* Ensure proper callback structure (#43)

### 6.8.2 rev17 (28 August 2025)

* Add [Sonnet](https://api.kde.org/sonnet-index.html) (#42)
* Simplify override structure (#41)
* Fix method mismatch in C ABI (#40)

### 6.8.2 rev16 (27 August 2025)

* Add [KGuiAddons](https://api.kde.org/kguiaddons-index.html) (#38)

### 6.8.2 rev15 (26 August 2025)

* Add [KCoreAddons](https://api.kde.org/kcoreaddons-index.html) (#37)

### 6.8.2 rev14 (25 August 2025)

* Add [KItemViews](https://api.kde.org/kitemviews-index.html) (#36)

### 6.8.2 rev13 (24 August 2025)

* Add [KConfig](https://api.kde.org/kconfig-index.html) and [KWidgetsAddons](https://api.kde.org/kwidgetsaddons-index.html) (#34)
* Add support for public variables (#33)

### 6.8.2 rev12 (23 August 2025)

* Add [QTermWidget](https://github.com/lxqt/qtermwidget) (#32)

### 6.8.2 rev11 (22 August 2025)

* **BREAKING CHANGE:** Fix some callback types (#31)
* Add [KI18n](https://api.kde.org/ki18n-index.html) (#30)

### 6.8.2 rev10 (20 August 2025)

* **BREAKING CHANGE:** Add [KCodecs](https://api.kde.org/kcodecs-index.html) and fix string-based slots (#29)

### 6.8.2 rev9 (19 August 2025)

* Add [Qt SQL](https://doc.qt.io/qt-6/qtsql-index.html) (#28)

### 6.8.2 rev8 (18 August 2025)

* **BREAKING CHANGE:** Add specific enum type resolution (#27)
* Fix enum handling in certain conditions, memory allocations, and scoped class cases (#26)

### 6.8.2 rev7 (15 August 2025)

* **BREAKING CHANGE:** Switch to per-library options in some cases

### 6.8.2 rev6 (14 August 2025)

* **BREAKING CHANGE:** Update documentation comments and certain enum conditions (#25)
* Optimize external command processing by batching files (#24)

### 6.8.2 rev5 (3 August 2025)

* Add qrc-zig and uic-zig for use with the Qt Resource System (#23)
* Replace brute force resolutions with data structures (#22)
* Update vtable information in documentation comments (#21)
* Add library support for Homebrew on macOS

### 6.8.2 rev4 (18 July 2025)

* **BREAKING CHANGE:** Update container type invocations, unblock QVariantList, and update some pointer types (#20)
* Update documentation URL for operator methods (#19)

### 6.8.2 rev3 (15 July 2025)

* Add projection for iterator types (#18)

### 6.8.2 rev2 (14 July 2025)

* **BREAKING CHANGE:** Remove non-digit method overloads (#17)

### 6.8.2 rev1 (6 July 2025)

* **BREAKING CHANGE:** Update to Qt 6.8 base (#16)

### 6.4.2 rev13 (3 July 2025)

* Fix formatting bug (#15)

### 6.4.2 rev12 (16 June 2025)

* Allow virtual classes for QAccessibleObject and QAccessibleWidget (#13)

### 6.4.2 rev11 (14 June 2025)

* Leverage consistent constness in internal bindings and wrappers (#12)

### 6.4.2 rev10 (31 May 2025)

* Breaking changes/improvements (#11)
  * Add private signals
  * Use consistent constness
  * Revamp virtual subclass design
  * Improve documentation URLs and default panic messages
  * Update C ABI imports and definitions
  * Remove dead code
  * See examples for user-facing API changes

### 6.4.2 rev9 (3 May 2025)

* Fix projection of QAnyStringView (#10)

### 6.4.2 rev8 (20 April 2025)

* Add [Qt PDF](https://doc.qt.io/qt-6/qtpdf-index.html) (#9)

### 6.4.2 rev7 (16 April 2025)

* **BREAKING CHANGE:** Fix C import structure (#8)

### 6.4.2 rev6 (14 April 2025)

* Revamp attempt at Windows support

### 6.4.2 rev5 (11 April 2025)

* Qt 6.9: Return type for QObjectData::dynamicMetaObject is now const (#7)

### 6.4.2 rev4 (31 March 2025)

* **BREAKING CHANGE:** Mark Qt Charts restricted (#6)

### 6.4.2 rev3 (30 March 2025)

* Add [Qt Charts](https://doc.qt.io/qt-6/qtcharts-index.html) (#4)

### 6.4.2 rev2 (23 March 2025)

* **BREAKING CHANGE:** Removing `QHostAddress_IsInSubnetWithSubnet` (#3)
  * This is generating an undefined symbol error when linked during compilation.

### 6.4.2 rev1 (7 March 2025)

* Initial release
