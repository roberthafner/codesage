
# Prerequisites

1. Container Management Platform (docker desktop or rancher desktop) 
2. BuildKit - Install BuildKit by following the instructions [here](https://docs.docker.com/build/buildkit/)

# Installation

1. Clone the project
2. Open a terminal and cd to the project directory.
3. Run the following command to build the docker image for the ingestion service:   
    ```
      ./go build
    ```
4. Run the following command to start the (jira, postres, and ingestion service) containers.
  
```bash
./go up
```
  
5. Configure Jira
    * Open a web browser and navigate to Jira using the URL `http://localhost:8080`.
    * On the "Setup application properties," accept the default values and click **Next**.
    * On the "Specify your license key" page, copy the **Server ID** value.
    * enerate trial license for Jira:
      * Log in to [my.atlassian.com](https://my.atlassian.com).
      * Click **New Trial License**.
      * Select **Jira Software (Data Center)**.
      * Enter your organization details and paste your Server ID.
      * Click **Generate License** and copy the key.
    * Return to the "Specify your license key" page, paste the license key, and click Next.
    * On the "Set up administrator account" page, enter your details (use `admin` for username/password) and click Next.
    * On the "Set up email notifications" page, accept the default values and click Next.
    * On the "Welcome to Jira" page, accept the default value and click Continue.
    * On the "Choose an avatar" page, click Next.
   
6. Create a Jira project.
    * Click "Create new project"
    * Enter "Gen-AI" for the Name field and "GENAI" for the Key. Click "Submit".   * Ignore the health check messages.
7. Define a Jira Webhook.
    * Click the "Administration" (gear icon) at the top right corner of the Jira dashboard.
    * Click the "System" option.
    * Scroll down to the bottom of the page and click "Webhooks" in the menu on the left side.
    * Click "Create Webhook"
    * Enter "Gen-AI Webhook" for the Name field and "http://host.docker.internal:8081/webhooks/jira" for the URL.
    * In the Events field, enter: labels = "codesage"
    * Select the "Updated" icon under "Issue" section.
    * Click "Create"


8. Create a Jira issue in the "Gen-AI" project with a label of "codesage".
9. Check the logs for the ingress service container. You should see something like the following showing jira invoked the webook on the ingestion-service.

```json
  {"time":"2026-01-31T22:51:28.269734353Z","level":"INFO","msg":"starting agent worker","task_context":"Key: GENAI-1, Summary: Test Issue"}
```
