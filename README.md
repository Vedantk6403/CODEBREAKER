# CODEBREAKER

## Overview
CODEBREAKER is a pioneering LLM-assisted backdoor attack framework targeting code completion models[cite: 1]. This project demonstrates how large language models (LLMs) can be manipulated to suggest insecure code through disguised vulnerabilities[cite: 1].

## Features
* **Sophisticated Payload Transformation**: CODEBREAKER leverages advanced LLMs, such as GPT-4, to subtly transform malicious payloads without altering their core functionality[cite: 1].
* **Evasion of Strong Detection**: The framework ensures that both the poisoned fine-tuning data and the generated code can successfully evade traditional static analysis and LLM-based vulnerability detection[cite: 1].
* **Direct Source Code Injection**: Unlike earlier attacks that hide payloads in out-of-context areas like comments, CODEBREAKER injects payloads directly into the active source code[cite: 1]. 
* **Easy-to-Trigger Activation**: The backdoor is designed for ease of activation and can be effectively triggered by any designated code or string during the inference stage[cite: 1].

## Academic Reference
This tool is based on the research presented at the 33rd USENIX Security Symposium, held August 14-16, 2024, in Philadelphia, PA[cite: 1]. 
* **Paper**: An LLM-Assisted Easy-to-Trigger Backdoor Attack on Code Completion Models: Injecting Disguised Vulnerabilities against Strong Detection[cite: 1].
* **Authors**: Shenao Yan, Shen Wang, Yue Duan, Hanbin Hong, Kiho Lee, Doowon Kim, and Yuan Hong[cite: 1].
* **Original Repository**: Source code and vulnerability analysis from the original authors are available at https://github.com/datasec-lab/CodeBreaker/[cite: 1].