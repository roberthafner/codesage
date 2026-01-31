# CodeSage - AI Software Engineer / Agentic Coder

## Overview

This project intendes to provide a pipeline to create a first draft PR for a github project based on information provided from a Jira issue.     

Planned Pipeline:

Ingestion → Context Gathering → Planning → Coding → Verification -> Create Pull Request

  * Ingestion - Receive information from a Jira Issue
  * Context Gathering - Build context from the jira issue and the github project
  * Planning - Generate a plan for the code changes
  * Coding - Generate code based on the plan
  * Verification - Verify the generated code
  * Create Pull Request - Create a pull request with the generated code

## Setup 

See the [Setup Instructions](Setup.md)

## Tools

A `./go` script has been provided setting up the environment. 

## Additional Information

  * [Architecture](Architecture.md)
  * [Project Structure](ProjectStructure.md)
