package shared

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func GetKubeCtx() ([]string, string) {
	kubeconfig := filepath.Join(os.Getenv("HOME"), ".kube", "config")
	config, err := clientcmd.LoadFromFile(kubeconfig)
	if err != nil {
		log.Fatal("Can't read from kubeconfig")
	}

	var names []string
	for name := range config.Contexts {

		names = append(names, name)
	}

	return names, config.CurrentContext
}

func GetPods(ctx string) []string {
	kubeconfig := filepath.Join(os.Getenv("HOME"), ".kube", "config")

	configOverrides := &clientcmd.ConfigOverrides{
		CurrentContext: ctx,
	}
	configLoadingRules := &clientcmd.ClientConfigLoadingRules{
		ExplicitPath: kubeconfig,
	}

	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(configLoadingRules, configOverrides)

	config, err := kubeConfig.ClientConfig()
	if err != nil {
		log.Fatal(err)
	}
	clientset, _ := kubernetes.NewForConfig(config)
	pods, err := clientset.CoreV1().Pods("quality-dashboard").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		log.Fatal(err)
	}
	podlist := []string{}
	for _, pod := range pods.Items {
		podlist = append(podlist, pod.Name)
	}
	return podlist
}

func detectTerminal() string {
	if os.Getenv("TERM_PROGRAM") == "iTerm.app" {
		return "iterm"
	} else if os.Getenv("TERM_PROGRAM") == "Apple_Terminal" {
		return "terminal"
	} else if runtime.GOOS == "linux" {
		return "gnome"
	}
	return "unknown"
}

func SpawnTerminalWithLogs(podName, namespace string, filter string) error {
	terminal := detectTerminal()
	command := fmt.Sprintf(filter, podName, namespace)
	title := fmt.Sprintf("Logs: %s", podName)

	var cmd *exec.Cmd

	switch terminal {
	case "iterm":
		// Escape double quotes for AppleScript
		escapedCommand := strings.ReplaceAll(command, `"`, `\"`)
		script := fmt.Sprintf(`
tell application "iTerm"
    create window with default profile
    tell current session of current window
        set name to "%s"
        write text "%s"
    end tell
end tell`, title, escapedCommand)
		cmd = exec.Command("osascript", "-e", script)

	case "terminal":
		// Escape double quotes for AppleScript
		escapedCommand := strings.ReplaceAll(command, `"`, `\"`)
		script := fmt.Sprintf(`
tell application "Terminal"
    do script "%s"
    set custom title of front window to "%s"
end tell`, escapedCommand, title)
		cmd = exec.Command("osascript", "-e", script)

	case "gnome":
		cmd = exec.Command("gnome-terminal", "--title", title, "--", "bash", "-c", command)

	default:
		return fmt.Errorf("unsupported terminal: %s", terminal)
	}

	return cmd.Start()
}

// func SpawnTerminalWithLogs(podName, namespace string, filter string) error {
// 	terminal := detectTerminal()
// 	// command := fmt.Sprintf("kubectl logs %s -n %s -f --tail=100 | less +F", podName, namespace)
// 	command := fmt.Sprintf(filter, podName, namespace)
// 	title := fmt.Sprintf("Logs: %s", podName)

// 	var cmd *exec.Cmd

// 	switch terminal {
// 	case "iterm":
// 		script := fmt.Sprintf(`
// tell application "iTerm"
//     create window with default profile
//     tell current session of current window
//         set name to "%s"
//         write text "%s"
//     end tell
// end tell`, title, command)
// 		cmd = exec.Command("osascript", "-e", script)

// 	case "terminal":
// 		script := fmt.Sprintf(`
// tell application "Terminal"
//     do script "%s"
//     set custom title of front window to "%s"
// end tell`, command, title)
// 		cmd = exec.Command("osascript", "-e", script)

// 	case "gnome":
// 		cmd = exec.Command("gnome-terminal", "--title", title, "--", "bash", "-c", command+"; exec bash")

// 	default:
// 		return fmt.Errorf("unsupported terminal: %s", terminal)
// 	}

// 	return cmd.Start()
// }
