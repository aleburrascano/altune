import SwiftUI

public enum Tokens {
    public enum Color {
        public enum Dark {
            public static let canvas = SwiftUI.Color(.sRGB, red: 0.07058823529411765, green: 0.07058823529411765, blue: 0.0784313725490196, opacity: 1)
            public static let surface1 = SwiftUI.Color(.sRGB, red: 0.10980392156862745, green: 0.10980392156862745, blue: 0.12549019607843137, opacity: 1)
            public static let surface2 = SwiftUI.Color(.sRGB, red: 0.13725490196078433, green: 0.13725490196078433, blue: 0.1568627450980392, opacity: 1)
            public static let border = SwiftUI.Color(.sRGB, red: 0.16470588235294117, green: 0.16470588235294117, blue: 0.18823529411764706, opacity: 1)
            public static let scrim = SwiftUI.Color(.sRGB, red: 0, green: 0, blue: 0, opacity: 0.6)
            public static let textPrimary = SwiftUI.Color(.sRGB, red: 0.9568627450980393, green: 0.9568627450980393, blue: 0.9647058823529412, opacity: 1)
            public static let textSecondary = SwiftUI.Color(.sRGB, red: 0.6509803921568628, green: 0.6509803921568628, blue: 0.6823529411764706, opacity: 1)
            public static let textTertiary = SwiftUI.Color(.sRGB, red: 0.5490196078431373, green: 0.5490196078431373, blue: 0.5882352941176471, opacity: 1)
            public static let accent = SwiftUI.Color(.sRGB, red: 0.17647058823529413, green: 0.3568627450980392, blue: 1, opacity: 1)
            public static let accentPressed = SwiftUI.Color(.sRGB, red: 0.1411764705882353, green: 0.29411764705882354, blue: 0.8392156862745098, opacity: 1)
            public static let accentTint = SwiftUI.Color(.sRGB, red: 0.17647058823529413, green: 0.3568627450980392, blue: 1, opacity: 0.25)
            public static let accentText = SwiftUI.Color(.sRGB, red: 0.4196078431372549, green: 0.5607843137254902, blue: 1, opacity: 1)
            public static let onAccent = SwiftUI.Color(.sRGB, red: 1, green: 1, blue: 1, opacity: 1)
            public static let warning = SwiftUI.Color(.sRGB, red: 0.9607843137254902, green: 0.7098039215686275, blue: 0.26666666666666666, opacity: 1)
            public static let danger = SwiftUI.Color(.sRGB, red: 1, green: 0.35294117647058826, blue: 0.37254901960784315, opacity: 1)
            public static let success = SwiftUI.Color(.sRGB, red: 0.23921568627450981, green: 0.8392156862745098, blue: 0.5490196078431373, opacity: 1)
            public static let heroGradientStart = SwiftUI.Color(.sRGB, red: 0.17647058823529413, green: 0.3568627450980392, blue: 1, opacity: 1)
            public static let heroGradientEnd = SwiftUI.Color(.sRGB, red: 0.3568627450980392, green: 0.5098039215686274, blue: 1, opacity: 1)
        }
        public enum Light {
            public static let canvas = SwiftUI.Color(.sRGB, red: 1, green: 1, blue: 1, opacity: 1)
            public static let surface1 = SwiftUI.Color(.sRGB, red: 0.9568627450980393, green: 0.9568627450980393, blue: 0.9686274509803922, opacity: 1)
            public static let surface2 = SwiftUI.Color(.sRGB, red: 1, green: 1, blue: 1, opacity: 1)
            public static let border = SwiftUI.Color(.sRGB, red: 0.8862745098039215, green: 0.8862745098039215, blue: 0.9098039215686274, opacity: 1)
            public static let scrim = SwiftUI.Color(.sRGB, red: 0, green: 0, blue: 0, opacity: 0.4)
            public static let textPrimary = SwiftUI.Color(.sRGB, red: 0.043137254901960784, green: 0.043137254901960784, blue: 0.058823529411764705, opacity: 1)
            public static let textSecondary = SwiftUI.Color(.sRGB, red: 0.3568627450980392, green: 0.3568627450980392, blue: 0.4, opacity: 1)
            public static let textTertiary = SwiftUI.Color(.sRGB, red: 0.6039215686274509, green: 0.6039215686274509, blue: 0.6509803921568628, opacity: 1)
            public static let accent = SwiftUI.Color(.sRGB, red: 0.17647058823529413, green: 0.3568627450980392, blue: 1, opacity: 1)
            public static let accentPressed = SwiftUI.Color(.sRGB, red: 0.1411764705882353, green: 0.29411764705882354, blue: 0.8392156862745098, opacity: 1)
            public static let accentTint = SwiftUI.Color(.sRGB, red: 0.17647058823529413, green: 0.3568627450980392, blue: 1, opacity: 0.12)
            public static let accentText = SwiftUI.Color(.sRGB, red: 0.17647058823529413, green: 0.3568627450980392, blue: 1, opacity: 1)
            public static let onAccent = SwiftUI.Color(.sRGB, red: 1, green: 1, blue: 1, opacity: 1)
            public static let warning = SwiftUI.Color(.sRGB, red: 0.7803921568627451, green: 0.4980392156862745, blue: 0.07058823529411765, opacity: 1)
            public static let danger = SwiftUI.Color(.sRGB, red: 0.8, green: 0.1843137254901961, blue: 0.21176470588235294, opacity: 1)
            public static let success = SwiftUI.Color(.sRGB, red: 0.047058823529411764, green: 0.47843137254901963, blue: 0.29411764705882354, opacity: 1)
            public static let heroGradientStart = SwiftUI.Color(.sRGB, red: 0.17647058823529413, green: 0.3568627450980392, blue: 1, opacity: 1)
            public static let heroGradientEnd = SwiftUI.Color(.sRGB, red: 0.3568627450980392, green: 0.5098039215686274, blue: 1, opacity: 1)
        }
    }

    public enum Spacing {
        public static let none: CGFloat = 0
        public static let _2xs: CGFloat = 2
        public static let xs: CGFloat = 4
        public static let sm: CGFloat = 8
        public static let md: CGFloat = 12
        public static let lg: CGFloat = 16
        public static let xl: CGFloat = 20
        public static let _2xl: CGFloat = 24
        public static let _3xl: CGFloat = 32
        public static let _4xl: CGFloat = 40
        public static let _5xl: CGFloat = 48
    }

    public enum Radius {
        public static let sm: CGFloat = 8
        public static let md: CGFloat = 12
        public static let lg: CGFloat = 16
        public static let xl: CGFloat = 24
        public static let full: CGFloat = 999
    }

    public enum Size {
        public static let minInteractiveHeight: CGFloat = 48
        public static let touchTarget: CGFloat = 44
        public static let sheetTopRadius: CGFloat = 20
        public static let pillPaddingVertical: CGFloat = 10
    }

    public enum BorderWidth {
        public static let emphasis: CGFloat = 2
    }

    public enum SheetGrabber {
        public static let width: CGFloat = 36
        public static let height: CGFloat = 4
        public static let borderRadius: CGFloat = 2
    }

    public enum FontFamily {
        public static let displaySemiBold: String = "PlusJakartaSans_700Bold"
        public static let displayMedium: String = "PlusJakartaSans_600SemiBold"
        public static let bodyRegular: String = "Inter_400Regular"
        public static let bodyMedium: String = "Inter_500Medium"
        public static let bodySemiBold: String = "Inter_600SemiBold"
    }

    public enum TextStyle {
        public enum DisplayL {
            public static let fontFamily: String = "PlusJakartaSans_700Bold"
            public static let fontSize: CGFloat = 28
            public static let lineHeight: CGFloat = 34
            public static let letterSpacing: CGFloat = -0.5
        }
        public enum Editorial {
            public static let fontFamily: String = "PlusJakartaSans_700Bold"
            public static let fontSize: CGFloat = 34
            public static let lineHeight: CGFloat = 38
            public static let letterSpacing: CGFloat = -1
        }
        public enum Title {
            public static let fontFamily: String = "PlusJakartaSans_600SemiBold"
            public static let fontSize: CGFloat = 20
            public static let lineHeight: CGFloat = 26
        }
        public enum Body {
            public static let fontFamily: String = "Inter_400Regular"
            public static let fontSize: CGFloat = 16
            public static let lineHeight: CGFloat = 22
        }
        public enum BodyStrong {
            public static let fontFamily: String = "Inter_600SemiBold"
            public static let fontSize: CGFloat = 16
            public static let lineHeight: CGFloat = 22
        }
        public enum Label {
            public static let fontFamily: String = "Inter_500Medium"
            public static let fontSize: CGFloat = 14
            public static let lineHeight: CGFloat = 18
        }
        public enum Caption {
            public static let fontFamily: String = "Inter_500Medium"
            public static let fontSize: CGFloat = 12
            public static let lineHeight: CGFloat = 16
        }
        public enum Overline {
            public static let fontFamily: String = "Inter_600SemiBold"
            public static let fontSize: CGFloat = 10
            public static let lineHeight: CGFloat = 13
            public static let letterSpacing: CGFloat = 0.8
        }
    }

    public enum Opacity {
        public static let pressed: Double = 0.6
        public static let pressedSubtle: Double = 0.85
        public static let dimmed: Double = 0.7
        public static let disabled: Double = 0.5
    }

    public enum ZLayer {
        public static let searchField: Double = 10
        public static let suggestions: Double = 20
    }

    public enum Shadow {
        public enum Cover {
            public static let color = SwiftUI.Color(.sRGB, red: 0, green: 0, blue: 0, opacity: 0.45)
            public static let offsetX: CGFloat = 0
            public static let offsetY: CGFloat = 8
            public static let blur: CGFloat = 24
            public static let spread: CGFloat = 0
        }
    }
}
