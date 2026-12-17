package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

var gitPath = "tools/git/cmd/git.exe"
var configPath = "config/.gitconfig"
var gitUsername = ""
var gitEmail = ""

var projects = []Project{}

type Project struct {
	name     string
	path     string
	fileInfo os.FileInfo
}

func main() {
	verifySetup()
	home()
}

func verifySetup() {
	exists, err := fileExists(configPath)

	if !exists {
		createGitConfig()
	}

	cmd := exec.Command(
		gitPath,
		"config",
		"--file",
		configPath,
		"--get",
		"user.name",
	)

	output, err := cmd.Output()

	if err != nil {
		fmt.Println(err)
		return
	}

	username := string(output)

	cmd = exec.Command(
		gitPath,
		"config",
		"--file",
		configPath,
		"--get",
		"user.email",
	)

	output, err = cmd.Output()

	if err != nil {
		fmt.Println(err)
		return
	}

	email := string(output)

	fmt.Println(username)
	fmt.Println(email)

	if strings.TrimSpace(username) == "" || strings.TrimSpace(email) == "" {
		setupGit()
	} else {
		gitUsername = strings.TrimSpace(username)
		gitEmail = strings.TrimSpace(email)
	}
}

func createGitConfig() {
	file := createFile(".gitconfig", "config/")

	_, err := file.WriteString(`
[user]
	name = 
	email = 

[init]
    defaultBranch = main

[core]
    editor = code --wait
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
}

func createFile(name string, locale string) os.File {
	file, err := os.Create(locale + name)
	if err != nil {
		log.Fatal(err)
	}
	return *file
}

func fileExists(caminho string) (bool, error) {
	info, err := os.Stat(caminho)
	if err == nil {
		return !info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func setupGit() {
	username := ""
	email := ""

	username = askQuestion("Insira seu nome de usuário", false)
	email = askQuestion("Agora insira seu e-mail", false)

	setupGitInfo(username, email)
}

func setupGitInfo(username string, email string) {
	cmd := exec.Command(
		gitPath,
		"config",
		"--file",
		configPath,
		"user.name",
		username,
	)

	err := cmd.Run()

	if err != nil {
		print(err)
	}

	cmd = exec.Command(
		gitPath,
		"config",
		"--file",
		configPath,
		"user.email",
		email,
	)

	err = cmd.Run()

	if err != nil {
		print(err)
	}

	gitUsername = username
	gitEmail = email
}

func loadProjects() {
	projects = []Project{}
	dirRead, err := os.Open("projects/")
	if err != nil {
		fmt.Println(err)
		panic("O que você fez com a pasta, meu querido?")
	}

	dirFiles, err := dirRead.Readdir(0)
	if err != nil {
		fmt.Println(err)
		panic("O que você fez com a pasta, meu querido?")
	}

	foundProjects := []Project{}
	for _, fileHere := range dirFiles {
		if fileHere.IsDir() && isGitRepo(fileHere) {
			foundProjects = append(foundProjects, Project{
				name:     fileHere.Name(),
				path:     "projects/" + fileHere.Name(),
				fileInfo: fileHere,
			})
		}
	}

	dirRead.Close()
	projects = foundProjects
}

func askQuestion(question string, canBeNull bool) string {
	scanner := bufio.NewScanner(os.Stdin)
	input := ""
	for {
		print(question + ": ")
		if scanner.Scan() {
			input = scanner.Text()
			if canBeNull || input != "" {
				break
			} else {
				print("qual é? Digita aí maninho \n")
			}
		}
		if scanner.Err() != nil {
			print(scanner.Err().Error())
		}
	}
	return input
}

func isGitRepo(file os.FileInfo) bool {
	gitPath := filepath.Join(string("projects/"+file.Name()), ".git")

	fmt.Println(gitPath)

	_, err := os.Stat(gitPath)
	return err == nil
}

func clearTerminal() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func home() {
	exit := false
	logo := `
	▄▄▄▄▄▄  ▄▄▄▄▄▄▄ ▄▄▄ ▄▄▄ ▄▄▄▄▄▄  ▄▄▄▄▄▄▄ ▄▄▄▄▄▄▄ ▄▄▄ ▄▄▄ ▄▄▄▄▄▄▄
	███ ███ ███ ▀▀▀ ███ ███ ███ ███ ███ ███   ███   ███ ███ ███ ▀▀▀
	███ ███ ███▀    ███ ███ ███ ███ ███▄██▀   ███   ███ ███ ███▀   
	███▄███ ███▄███ ▀██▄██▀ ███▄███ ███ ███ ▄▄███▄▄ ▀██▄██▀ ███▄███
	▀▀▀▀▀▀  ▀▀▀▀▀▀▀   ▀▀▀   ▀▀▀▀▀▀  ▀▀▀ ▀▀▀ ▀▀▀▀▀▀▀   ▀▀▀   ▀▀▀▀▀▀▀
`
	for {
		loadProjects()
		clearTerminal()
		fmt.Println("███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████")
		fmt.Println(logo)
		fmt.Println("███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████ ███████")
		fmt.Println("")
		fmt.Println("")
		fmt.Println("")
		fmt.Println("Bem-vindo.")
		fmt.Println("Selecione um projeto:")

		fmt.Printf("\n[x] - Excluir projeto")
		fmt.Printf("\n[a] - Novo projeto")
		fmt.Println("")
		for index, value := range projects {
			fmt.Printf("\n[%v] - %s", index+1, value.name)
		}
		fmt.Println("")
		fmt.Printf("\n[exit] - sair")

		fmt.Println("")

		input := askQuestion("Escolha", false)

		if !isInteger(input) {
			exit = evaluateOtherOptions(input)
		} else {
			num, err := strconv.Atoi(input)
			if err == nil && isInteger(input) && num > 0 && num <= len(projects) {
				openRepo(projects[num-1].name)
			}
		}

		if exit {
			break
		}
	}

}

func isInteger(input string) bool {
	_, err := strconv.Atoi(input)
	return err == nil
}

func cloneRepository(url string, projectName string) {
	cmd := exec.Command(gitPath, "clone", "https://github.com/"+url, "projects/"+projectName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Command failed: %v\nOutput: %s\n", err, string(output))
		return
	}
	openRepo(projectName)
}

func openRepo(name string) {
	projectPath := filepath.Join("projects", name)

	cmd := exec.Command("code", projectPath)
	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to open VS Code: %v", err)
	}
}

func evaluateOtherOptions(input string) bool {
	switch input {
	case "x":
		projectName := askQuestion("Informe o projeto que deseja excluir (deixe em branco para voltar)", true)

		if projectName == "" {
			return false
		}

		err := os.RemoveAll("projects/" + projectName)
		if err != nil {
			log.Fatal(err)
		}
		return false

	case "a":
		username := askQuestion("Informe o usuário que é dono do projeto (deixe em branco caso seja você)", true)

		repositoryName := askQuestion("Informe o nome do repositório", false)

		if repositoryName == "" {
			log.Fatal("Vamos digitar algo de verdade, vamos?")
		}

		if username == "" {
			username = gitUsername
		}
		cloneRepository(username+"/"+repositoryName, repositoryName)
		return false
	case "exit":
		return true
	}
	return false
}
