# Changelog

## v1.0.0 - 2019-03-10
* plugins: a job `script` may call an external
  executable on PATH (see cloudpipe-plugins for the
  first ones); the pipe.yaml schema is unchanged
* top-level env is exported to every job
* retry: a failed job is re-run once by default
* status: exit code 0 ok, 1 job failed, 2 bad config

## v0.1.0 - 2018-04-20
* pipe.yaml: name, jobs (script, deps, timeout), env
* runner: parallel jobs, dependency order, cycle detection
