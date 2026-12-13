#!/usr/bin/python3 -I
"""Point the three navigation buttons at wf-nav. Keeps the original as NavigationPanelComponent.qml.orig."""
import os, shutil
P = "/usr/share/plasma/plasmoids/org.kde.plasma.mobile.taskpanel/contents/ui/NavigationPanelComponent.qml"
if not os.path.exists(P + ".orig"):
    shutil.copy2(P, P + ".orig")
s = open(P + ".orig").read()

def sub(old, new):
    global s
    assert s.count(old) == 1, old
    s = s.replace(old, new)

sub("import org.kde.taskmanager as TaskManager\n",
    "import org.kde.taskmanager as TaskManager\nimport org.kde.plasma.plasma5support as P5Support\n")
sub("""    TaskManager.VirtualDesktopInfo {""", """    // Wayfire: KDE cannot see its windows, so the buttons go through wf-nav
    P5Support.DataSource {
        id: wfNav
        engine: "executable"
        onNewData: (source, data) => disconnectSource(source)
        function run(action) { connectSource("/usr/local/bin/wf-nav " + action + " # " + Date.now()) }
    }

    TaskManager.VirtualDesktopInfo {""")
sub("Plasmoid.triggerTaskSwitcher();", 'wfNav.run("switcher");')
sub("MobileShellState.ShellDBusClient.openHomeScreen();",
    'wfNav.run("home");\n            MobileShellState.ShellDBusClient.openHomeScreen();')
sub("enabled: Keyboards.KWinVirtualKeyboard.active || WindowPlugin.WindowUtil.hasCloseableActiveWindow", "enabled: true")
sub("""            } else if (WindowPlugin.WindowUtil.hasCloseableActiveWindow) {
                // if task switcher is closed, but there is an active window
                if (tasksModel.activeTask !== 0) {
                    tasksModel.requestClose(tasksModel.activeTask);
                }
            }""", """            } else {
                wfNav.run("close");
            }""")
sub("""        visible: ShellSettings.Settings.alwaysShowKeyboardToggleOnNavigationPanel ||
                 (Keyboards.KWinVirtualKeyboard.available && !Keyboards.KWinVirtualKeyboard.activeClientSupportsTextInput)""", "        visible: true")
sub("""            if (Keyboards.KWinVirtualKeyboard.active) {
                Keyboards.KWinVirtualKeyboard.active = false;
            } else {
                Keyboards.KWinVirtualKeyboard.forceActivate();
            }""", """            wfNav.run("keyboard");""")
open(P, "w").write(s)
print("patched")
