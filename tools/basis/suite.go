package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var jres = []string{"17", "21"}

func testSuite(suite string, rs []release) error {
	dir := "dist/tests/" + suite + "/"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	rows := [][]string{{"Version", "Image", "Id", "Java", "Status", "Engine"}}
	failed := 0
	for _, r := range rs {
		local, err := r.localImage()
		if err != nil {
			return err
		}

		// Run the two JREs concurrently. Record every case even if one fails.
		results := make([][]string, len(jres))
		var wg sync.WaitGroup
		for i, java := range jres {
			wg.Go(func() {
				path := dir + r.key() + "-j" + java + ".log"
				status := "PASS"
				if err := testCase(path, suite, local.ID, r, java); err != nil {
					status = "FAIL"
					fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
				}
				fmt.Printf("%s %s %s Java %s (%s)\n", status, suite, r.key(), java, path)
				results[i] = []string{r.version, r.image, local.ID, java, status, r.engine}
			})
		}
		wg.Wait()
		for _, row := range results {
			if row[4] == "FAIL" {
				failed++
			}
			rows = append(rows, row)
		}
	}
	if err := writeCSV(dir+"results.csv", rows); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d failed %s cases", failed, suite)
	}
	return nil
}

func runArgs(java string) []string {
	args := []string{"run", "--pull=never", "--cap-drop=ALL", "--security-opt=no-new-privileges"}
	// Exercise the image default for Java 17.
	if java == "21" {
		args = append(args, "-e", "JAVA_VERSION=21")
	}
	return args
}

func testCase(path, suite, id string, r release, java string) error {
	log, err := os.Create(path)
	if err != nil {
		return err
	}
	defer log.Close()
	fmt.Fprintf(log, "Testing %s on Java %s (%s)\n", r.key(), java, id)
	args := runArgs(java)
	if suite == "cluster" {
		return cluster(log, args, id, java, r.engine)
	}
	script, err := os.Open("tests/" + r.engine + "-smoke.sh")
	if err != nil {
		return err
	}
	defer script.Close()
	args = append(args, "--rm", "-i", "--network=none", "--hostname=localhost", id, "bash", "-s", "--", r.version, java)
	cmd := exec.Command("docker", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = script, log, log
	return cmd.Run()
}

func cluster(log io.Writer, args []string, id, java, engine string) (err error) {
	network, err := output("docker", "network", "create", "--internal", "basis-"+strings.ToLower(rand.Text()))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, run(log, "docker", "network", "rm", network)) }()

	args = append(args, "-d", "--network", network)
	master, worker := []string{"jobmanager"}, []string{"taskmanager"}
	ready := "Successful registration at resource manager"
	job := []string{"flink", "run", "-m", "jm:8081", "-p", "1", "examples/streaming/WordCount.jar"}
	if engine == "spark" {
		master = []string{"spark-class", "org.apache.spark.deploy.master.Master", "--host", "jm", "--port", "7077"}
		worker = []string{"spark-class", "org.apache.spark.deploy.worker.Worker", "--host", "tm", "--cores", "2", "--memory", "2g", "spark://jm:7077"}
		ready = "Successfully registered with master"
		job = []string{"spark-submit", "--master", "spark://jm:7077", "--conf", "spark.driver.host=jm", "--conf", "spark.ui.enabled=false", "/opt/spark/examples/src/main/python/pi.py", "4"}
	} else {
		args = append(args, "-e", "JOB_MANAGER_RPC_ADDRESS=jm", "-e", "FLINK_PROPERTIES=rest.address: jm")
	}
	start := func(alias string, command []string) (string, error) {
		return output("docker", append(append(args, "--network-alias", alias, id), command...)...)
	}
	cleanup := func(container string) {
		if err != nil {
			_ = run(log, "docker", "logs", "--tail", "30", container)
		}
		err = errors.Join(err, run(log, "docker", "rm", "-f", container))
	}
	jm, err := start("jm", master)
	if err != nil {
		return err
	}
	defer cleanup(jm)
	tm, err := start("tm", worker)
	if err != nil {
		return err
	}
	defer cleanup(tm)

	deadline := time.Now().Add(time.Minute)
	for {
		logs, e := exec.Command("docker", "logs", tm).CombinedOutput()
		if e != nil {
			return fmt.Errorf("taskmanager logs: %w: %s", e, logs)
		}
		if strings.Contains(string(logs), ready) {
			break
		}
		running, e := output("docker", "inspect", "--format", "{{.State.Running}}", jm, tm)
		if e != nil {
			return e
		}
		if strings.Contains(running, "false") {
			return errors.New("cluster exited before registration")
		}
		if time.Now().After(deadline) {
			return errors.New("worker registration timed out")
		}
		time.Sleep(time.Second)
	}
	for _, container := range []string{jm, tm} {
		binary, e := output("docker", "exec", container, "readlink", "/proc/1/exe")
		if e != nil {
			return e
		}
		if binary != "/usr/lib/jvm/java-"+java+"-openjdk/bin/java" {
			return fmt.Errorf("expected Java %s, got %s", java, binary)
		}
	}
	return run(log, "docker", append([]string{"exec", jm, "timeout", "90", "basis-java"}, job...)...)
}
