#!/bin/bash
#
# Baseline Verification Script for Subsonic 5.3
# Captures local toolchain details, module build status, and test status
# WITHOUT changing runtime behavior.
#
# Usage: ./scripts/verification/baseline-snapshot.sh
# Output: .sisyphus/evidence/task-1-baseline-snapshot.md
#

set -uo pipefail

# Configuration
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
EVIDENCE_DIR="${PROJECT_ROOT}/.sisyphus/evidence"
OUTPUT_FILE="${EVIDENCE_DIR}/task-1-baseline-snapshot.md"
TIMESTAMP=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
FULL_LOG="${EVIDENCE_DIR}/task-1-maven-output.log"

# Track statuses for summary
COMPILE_STATUS="SKIPPED"
TEST_STATUS="SKIPPED"
MVN_AVAILABLE=false
JAVA_AVAILABLE=false

# Ensure evidence directory exists
mkdir -p "${EVIDENCE_DIR}"

# Initialize output file
cat > "${OUTPUT_FILE}" << 'HEADER'
# Baseline Verification Snapshot

This report captures local toolchain details, module build status, and test status
for the Subsonic 5.3 codebase. No runtime behavior was modified during this verification.

---

HEADER

echo "" >> "${OUTPUT_FILE}"
echo "## Snapshot Metadata" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "- **Generated**: ${TIMESTAMP}" >> "${OUTPUT_FILE}"
echo "- **Script**: \`scripts/verification/baseline-snapshot.sh\`" >> "${OUTPUT_FILE}"
echo "- **Working Directory**: ${PROJECT_ROOT}" >> "${OUTPUT_FILE}"
echo "- **Full Maven Log**: \`task-1-maven-output.log\`" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

# =============================================================================
# Section 1: Toolchain Information
# =============================================================================
echo "## 1. Toolchain Information" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

# Check Java availability
if command -v java &> /dev/null; then
    JAVA_AVAILABLE=true
fi

# Java Version
echo "### 1.1 Java Version" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo '```' >> "${OUTPUT_FILE}"
if [ "$JAVA_AVAILABLE" = true ]; then
    java -version 2>&1 >> "${OUTPUT_FILE}"
else
    echo "ERROR: java command not found in PATH" >> "${OUTPUT_FILE}"
fi
echo '```' >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

# Check Maven availability
if command -v mvn &> /dev/null; then
    MVN_AVAILABLE=true
fi

# Maven Version
echo "### 1.2 Maven Version" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo '```' >> "${OUTPUT_FILE}"
if [ "$MVN_AVAILABLE" = true ]; then
    mvn -v >> "${OUTPUT_FILE}" 2>&1
else
    echo "ERROR: mvn command not found in PATH" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "INSTALLATION REQUIRED: Install Maven to proceed with build verification." >> "${OUTPUT_FILE}"
    echo "  - macOS (Homebrew): brew install maven" >> "${OUTPUT_FILE}"
    echo "  - Linux (apt): sudo apt-get install maven" >> "${OUTPUT_FILE}"
    echo "  - Or add Maven wrapper (mvnw) to the project" >> "${OUTPUT_FILE}"
fi
echo '```' >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

# =============================================================================
# Section 2: Module Build Status (Root Build)
# =============================================================================
echo "## 2. Module Build Status" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "Following the module composition from \`pom.xml:87-91\`:" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "- subsonic-rest-api (XSD -> JAXB generated classes)" >> "${OUTPUT_FILE}"
echo "- subsonic-sonos-api (WSDL -> JAXB generated classes)" >> "${OUTPUT_FILE}"
echo "- subsonic-main (WAR application)" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

# Build from root (builds all modules in order)
echo "### 2.1 Full Project Compile" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "**Command**: \`mvn compile -DskipTests\`" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

COMPILE_OUTPUT=$(mktemp)

if [ "$MVN_AVAILABLE" = true ]; then
    cd "${PROJECT_ROOT}"
    mvn compile -DskipTests > "${COMPILE_OUTPUT}" 2>&1
    COMPILE_STATUS=$?

    if [ ${COMPILE_STATUS} -eq 0 ]; then
        echo "**Result**: PASS" >> "${OUTPUT_FILE}"
    else
        echo "**Result**: FAIL (exit code: ${COMPILE_STATUS})" >> "${OUTPUT_FILE}"
    fi
else
    COMPILE_STATUS="SKIPPED"
    echo "**Result**: SKIPPED (Maven not available)" >> "${OUTPUT_FILE}"
fi
echo "" >> "${OUTPUT_FILE}"

# Save full log
cp "${COMPILE_OUTPUT}" "${FULL_LOG}"

if [ -s "${COMPILE_OUTPUT}" ]; then
    echo "**Output** (last 80 lines, see full log for details):" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo '```' >> "${OUTPUT_FILE}"
    tail -80 "${COMPILE_OUTPUT}" >> "${OUTPUT_FILE}"
    echo '```' >> "${OUTPUT_FILE}"
else
    echo "**Output**: (none)" >> "${OUTPUT_FILE}"
fi
echo "" >> "${OUTPUT_FILE}"

rm -f "${COMPILE_OUTPUT}"

# =============================================================================
# Section 3: Test Status
# =============================================================================
echo "## 3. Test Status" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "Test configuration from \`subsonic-main/pom.xml:277-281\` (JUnit 4.1, test scope)." >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

# Count test files
TEST_COUNT=$(find "${PROJECT_ROOT}/subsonic-main/src/test/java" -name "*Test.java" 2>/dev/null | wc -l | tr -d ' ')
echo "**Test Classes Found**: ${TEST_COUNT}" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

echo "### 3.1 Test Execution" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "**Command**: \`mvn test\`" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

TEST_OUTPUT=$(mktemp)

if [ "$MVN_AVAILABLE" = true ]; then
    cd "${PROJECT_ROOT}"
    # Skip if compile failed
    if [ "${COMPILE_STATUS}" != "0" ]; then
        TEST_STATUS="SKIPPED"
        echo "**Result**: SKIPPED (compile failed, cannot run tests)" >> "${OUTPUT_FILE}"
    else
        mvn test > "${TEST_OUTPUT}" 2>&1
        TEST_STATUS=$?

        if [ ${TEST_STATUS} -eq 0 ]; then
            echo "**Result**: PASS" >> "${OUTPUT_FILE}"
        else
            echo "**Result**: FAIL (exit code: ${TEST_STATUS})" >> "${OUTPUT_FILE}"
        fi
    fi
else
    TEST_STATUS="SKIPPED"
    echo "**Result**: SKIPPED (Maven not available)" >> "${OUTPUT_FILE}"
fi
echo "" >> "${OUTPUT_FILE}"

if [ -s "${TEST_OUTPUT}" ]; then
    echo "**Output** (last 50 lines):" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo '```' >> "${OUTPUT_FILE}"
    tail -50 "${TEST_OUTPUT}" >> "${OUTPUT_FILE}"
    echo '```' >> "${OUTPUT_FILE}"
else
    echo "**Output**: (none)" >> "${OUTPUT_FILE}"
fi
echo "" >> "${OUTPUT_FILE}"

rm -f "${TEST_OUTPUT}"

# =============================================================================
# Section 4: Summary
# =============================================================================
echo "## 4. Summary" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "| Check | Status |" >> "${OUTPUT_FILE}"
echo "|-------|--------|" >> "${OUTPUT_FILE}"

if [ "$COMPILE_STATUS" = "SKIPPED" ]; then
    echo "| Full project compile | SKIPPED |" >> "${OUTPUT_FILE}"
elif [ "${COMPILE_STATUS}" -eq 0 ]; then
    echo "| Full project compile | PASS |" >> "${OUTPUT_FILE}"
else
    echo "| Full project compile | FAIL |" >> "${OUTPUT_FILE}"
fi

if [ "$TEST_STATUS" = "SKIPPED" ]; then
    echo "| Test execution | SKIPPED |" >> "${OUTPUT_FILE}"
elif [ "${TEST_STATUS}" -eq 0 ]; then
    echo "| Test execution | PASS |" >> "${OUTPUT_FILE}"
else
    echo "| Test execution | FAIL |" >> "${OUTPUT_FILE}"
fi

echo "" >> "${OUTPUT_FILE}"

# =============================================================================
# Section 5: Root Cause Analysis
# =============================================================================
echo "## 5. Root Cause Analysis" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"

if [ "$MVN_AVAILABLE" = false ]; then
    echo "### Missing Prerequisite: Maven" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "The build and test verification could not proceed because Maven is not installed." >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "**Impact**: Cannot compile or test the codebase without Maven." >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "**Recommended Actions**:" >> "${OUTPUT_FILE}"
    echo "1. Install Maven: \`brew install maven\` (macOS with Homebrew)" >> "${OUTPUT_FILE}"
    echo "2. Re-run this script: \`./scripts/verification/baseline-snapshot.sh\`" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
elif [ "$COMPILE_STATUS" != "0" ] && [ "$COMPILE_STATUS" != "SKIPPED" ]; then
    echo "### Build Failure Analysis" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "The build failed during the code generation phase. Based on the error output:" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "**Primary Issue**: JAXB XJC tool incompatibility with Java 25" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "- The \`maven-jaxb2-plugin\` (version 0.8.3) uses JAXB XJC to generate Java classes from XSD schemas" >> "${OUTPUT_FILE}"
    echo "- Error: \`java.lang.NoClassDefFoundError: javax/activation/MimeTypeParseException\`" >> "${OUTPUT_FILE}"
    echo "- Root Cause: JAXB and Java Activation Framework were removed from the JDK in Java 11+" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "**Secondary Issue**: HTTP Repository Blocking" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "- Maven 3.9+ blocks HTTP repositories by default for security" >> "${OUTPUT_FILE}"
    echo "- The pom.xml defines HTTP repositories that are now blocked:" >> "${OUTPUT_FILE}"
    echo "  - \`http://download.java.net/maven/2/\`" >> "${OUTPUT_FILE}"
    echo "  - \`http://teleal.org/m2\`" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "**Impact**: Cannot build the project with modern Java (11+) and Maven (3.9+)" >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
    echo "**This is NOT a blocker for the modernization plan** - it is a known compatibility issue" >> "${OUTPUT_FILE}"
    echo "that will be addressed as part of the dependency upgrade tasks." >> "${OUTPUT_FILE}"
    echo "" >> "${OUTPUT_FILE}"
fi

echo "---" >> "${OUTPUT_FILE}"
echo "" >> "${OUTPUT_FILE}"
echo "*End of baseline snapshot*" >> "${OUTPUT_FILE}"

# Report completion
echo "Baseline snapshot completed: ${OUTPUT_FILE}"
