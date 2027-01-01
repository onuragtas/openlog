# Check that programs come from your CI

If somebody breaks in and replaces your program, it still has the same name, in the same place. Its hash is another one. Your CI tells openlog the hash of everything it builds, the hosts tell what runs, and a program that no build produced becomes a finding.

It works for programs that systemd services run and for container images. Services on Python, Node.js, Java or another interpreter are not checked, unless you ship them as an image.

## 1. Before you start

- For programs: the [security sensor](security-sensor.md) on the hosts.
- For images: the infra agent with access to Docker, containerd or CRI-O.

## 2. Create a key for the CI

Under **Settings → API keys** create a key with the role **Build writer**. It can only say what was built. Store it as a secret of your CI with the name `OPENLOG_BUILD_KEY`.

## 3. Add a step to the pipeline

Run it after the build, on exactly the files that are deployed: signing, stripping or compressing a file afterwards changes its hash. The page **Security → Program origin** shows these steps with the address of your openlog.

### GitHub Actions

```yaml
- name: Tell openlog what was built
  env:
    OPENLOG_BUILD_KEY: ${{ secrets.OPENLOG_BUILD_KEY }}
  run: |
    list=$(for f in dist/*; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)
    printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "$GITHUB_REPOSITORY" "$GITHUB_RUN_NUMBER" "$GITHUB_SHA" "${list%,}" |
      curl -fsS "https://apm.resoft.org/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-
```

### GitLab CI

```yaml
report-build:
  stage: deploy
  script:
    - |
      list=$(for f in dist/*; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)
      printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "$CI_PROJECT_PATH" "$CI_PIPELINE_IID" "$CI_COMMIT_SHA" "${list%,}" |
        curl -fsS "https://apm.resoft.org/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-
```

### Jenkins

```groovy
stage('Tell openlog what was built') {
  steps {
    withCredentials([string(credentialsId: 'openlog-build-key', variable: 'OPENLOG_BUILD_KEY')]) {
      sh '''
        list=$(for f in dist/*; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)
        printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "$JOB_NAME" "$BUILD_NUMBER" "$GIT_COMMIT" "${list%,}" |
          curl -fsS "https://apm.resoft.org/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-
      '''
    }
  }
}
```

### One job for all of Jenkins

If many pipelines would have to change, run [`report-jenkins-builds.sh`](https://github.com/onuragtas/openlog/blob/master/scripts/report-jenkins-builds.sh) on the Jenkins controller instead. It reads the **archived artifacts** of the last 50 successful builds of every job and sends their hashes; openlog gets no access to Jenkins. A job that archives nothing (`archiveArtifacts`) is not covered, and neither are container images.

```sh
# crontab of the user jenkins; the file holds OPENLOG_BUILD_KEY=... and only that user can read it
*/5 * * * * . /var/lib/jenkins/.openlog-build-key && export OPENLOG_BUILD_KEY && sh /usr/local/bin/report-jenkins-builds.sh --url https://apm.resoft.org
```

`--dry-run` shows what it would send. A build is sent once. Whoever can change the archive on the controller can make a program look right, as with every CI.

### Container images

Replace the line that begins with `list=` by these two, and run the step after `docker push` on the same machine. `IMAGE` is the name with its tag.

```sh
digest=$(docker inspect --format '{{index .RepoDigests 0}}' "$IMAGE" | cut -d @ -f 2)
list=$(printf '{"image":"%s","digest":"%s"},' "$IMAGE" "$digest")
```

## 4. Say what has to come from the CI

Under **Security → Program origin**:

- **Programs:** paths such as `/opt/*/*`. `*` is one name; `/srv/shop/**` is everything below. Name your own directories: `/opt/**` also covers programs of others, openlog's agents among them.
- **Images:** how your own images begin, such as `registry.example.com/shop/`.
- Choose **Preview** and save.

Within a minute the page lists what runs and what would be a finding. Nothing is reported yet.

## 5. Switch findings on

What runs now was built before your CI reported, so most of it is "in no build". Either deploy everything once more, or accept it with a reason; the next version is checked like any other. When the list is as it should be, choose **On**. The page says how many findings that opens.

## What you get

| Finding | Severity | It means |
|---|---|---|
| Program changed without a build | critical, sent at once | a build's program ran here, and now another one does |
| Program, or container image, that no build produced | high | copied by hand, built on the host, or a pipeline without the step |

A program is given 15 minutes before it is a finding, for pipelines that report after they deploy. Findings close by themselves when a program from a build runs again. Do you deploy something by hand on purpose? Accept its finding with a reason and a date.

## When it does not work

| You see | Do |
|---|---|
| The step fails with 403 | the key needs the role Build writer |
| The step fails with 400 | the answer names the artifact that is wrong; often a directory is in `dist` |
| Everything stays "in no build" | compare `sha256sum` of the file on the host with the one in the CI. Is it signed, stripped or packed after the step? |
| "does not report digests" | update the infra agent on that host |
| A program is missing | the sensor looks every 5 minutes and reads about 1 MB a second, so the first list of a host with large programs can take a quarter of an hour; `journalctl -u openlog-security-agent` |

Everything in detail: [the contract](../contracts/program-origin.md).
