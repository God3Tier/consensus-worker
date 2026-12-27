package yamlmodel

type JobTasks struct {
	TaskName     string            `yaml:"id"`
	Type         string            `yaml:"type"`
	Config       map[string]string `yaml:"config"`
	Dependencies []string          `yaml:"depends_on"`
}

type YamlFile struct {
	Name  string     `yaml:"name"`
	Tasks []JobTasks `yaml:"tasks"`
}
