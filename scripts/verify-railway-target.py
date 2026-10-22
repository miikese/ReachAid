"""Validate CLI inventory before an upload; never create infrastructure."""
import json
import os
import sys


def verify_target(project, project_id, environment_id, service_id):
    if project.get("id") != project_id:
        raise ValueError("Railway project does not match the configured existing project")
    environments = [edge["node"] for edge in project["environments"]["edges"]]
    if not any(env["id"] == environment_id and env["name"] == "production" for env in environments):
        raise ValueError("The configured production environment was not found")
    services = [edge["node"] for edge in project["services"]["edges"]]
    if not any(service["id"] == service_id and service["name"] == "reachaid" for service in services):
        raise ValueError("Target must be the existing reachaid application service")


if __name__ == "__main__":
    try:
        with open(sys.argv[1], encoding="utf-8") as stream:
            verify_target(json.load(stream), os.environ["RAILWAY_PROJECT_ID"],
                          os.environ["RAILWAY_ENVIRONMENT_ID"], os.environ["RAILWAY_SERVICE_ID"])
        print("Verified the existing ReachAid production target.")
    except (KeyError, ValueError, OSError) as error:
        sys.exit(f"Railway target verification failed: {error}")
