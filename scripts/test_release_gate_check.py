#!/usr/bin/env python3
"""Unit tests for release gate workflow evaluation helpers."""

import pathlib
import sys
import unittest
from unittest import mock

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))

import release_gate_check as gate


class WorkflowGreenTest(unittest.TestCase):
    def test_workflow_green_on_main_sha_success(self) -> None:
        runs = [
            {"status": "completed", "conclusion": "success", "headSha": "abc", "databaseId": 1},
            {"status": "completed", "conclusion": "success", "headSha": "other", "databaseId": 2},
        ]
        with mock.patch.object(gate, "workflow_runs", return_value=runs):
            with mock.patch.object(gate, "release_watch_run_validated", side_effect=[False, True]):
                self.assertTrue(gate.release_watch_chain_green())

    def test_workflow_green_on_main_sha_skip_only_chain(self) -> None:
        runs = [{"status": "completed", "conclusion": "success", "headSha": "abc", "databaseId": 1}]
        with mock.patch.object(gate, "workflow_runs", return_value=runs):
            with mock.patch.object(gate, "release_watch_run_validated", return_value=False):
                self.assertFalse(gate.release_watch_chain_green())

    def test_workflow_green_on_main_sha_failure_breaks_chain(self) -> None:
        runs = [{"status": "completed", "conclusion": "failure", "headSha": "abc", "databaseId": 1}]
        with mock.patch.object(gate, "workflow_runs", return_value=runs):
            self.assertFalse(gate.release_watch_chain_green())

    def test_release_watch_strict_green_requires_validated_in_chain(self) -> None:
        runs = [{"status": "completed", "conclusion": "success", "headSha": "abc", "databaseId": 1}]
        with mock.patch.object(gate, "workflow_runs", return_value=runs):
            with mock.patch.object(gate, "release_watch_run_validated", return_value=True):
                self.assertTrue(gate.release_watch_strict_green())

    def test_workflow_is_green_main_sha_mode(self) -> None:
        with mock.patch.object(gate, "release_watch_chain_green", return_value=True):
            self.assertTrue(
                gate.workflow_is_green(
                    gate.RELEASE_WATCH_WORKFLOW,
                    release_watch_mode="main_sha",
                )
            )

    def test_workflow_is_green_strict_uses_validated_latest(self) -> None:
        with mock.patch.object(gate, "release_watch_chain_green", return_value=False):
            self.assertFalse(
                gate.workflow_is_green(
                    gate.RELEASE_WATCH_WORKFLOW,
                    release_watch_mode="strict",
                )
            )


class GateResultTest(unittest.TestCase):
    def test_ready_to_tag_with_unreleased_commits(self) -> None:
        result = gate.GateResult(
            ci_gates_pass=True,
            version="0.1.87",
            tag="v0.1.87",
            unreleased_commits_on_main=3,
        )
        self.assertTrue(result.ready_to_tag)
        self.assertEqual(result.release_trigger, "unreleased_main_commits")

    def test_ready_to_tag_without_release_work(self) -> None:
        result = gate.GateResult(ci_gates_pass=True, version="0.1.87", tag="v0.1.87")
        self.assertFalse(result.ready_to_tag)

    def test_merged_compat_fix_is_not_a_blocker(self) -> None:
        result = gate.GateResult()
        with mock.patch.object(gate, "open_compatibility_issues", return_value=[252, 999]):
            with mock.patch.object(
                gate,
                "merged_closing_pull_requests",
                side_effect=lambda n: [254] if n == 252 else [],
            ):
                with mock.patch.object(gate, "workflow_is_green", return_value=True):
                    with mock.patch.object(gate, "awaiting_release_issues", return_value=[]):
                        with mock.patch.object(gate, "commits_ahead_of_latest_release", return_value=2):
                            with mock.patch.object(gate, "draft_release_tag", return_value=None):
                                evaluated = gate.evaluate_gate()
        self.assertIn("open compatibility issue #999", evaluated.blockers)
        self.assertNotIn("open compatibility issue #252", evaluated.blockers)
        self.assertEqual(evaluated.compatibility_issues_with_merged_fix, [252])
        self.assertEqual(evaluated.unreleased_commits_on_main, 2)
        self.assertIn("no draft release from Release Drafter", evaluated.blockers)

    def test_awaiting_release_takes_precedence(self) -> None:
        result = gate.GateResult(
            ci_gates_pass=True,
            version="0.1.87",
            tag="v0.1.87",
            awaiting_release_issues=[42],
            unreleased_commits_on_main=5,
        )
        self.assertEqual(result.release_trigger, "awaiting_release_issues")


class CountReleaseCommitsTest(unittest.TestCase):
    def test_housekeeping_commits_are_ignored(self) -> None:
        subjects = [
            "chore(release): cut CHANGELOG for v0.1.97 (#326)",
            "chore: refresh compatibility reports from CI (#323)",
        ]
        commits = [{"commit": {"message": s}} for s in subjects]
        self.assertEqual(gate.count_release_commits(commits), 0)

    def test_dependency_commits_count(self) -> None:
        commits = [{"commit": {"message": "chore(deps): bump the gomod group"}}]
        self.assertEqual(gate.count_release_commits(commits), 1)


class CutChangelogTest(unittest.TestCase):
    def test_cut_changelog_inserts_version_section(self) -> None:
        from release_housekeeping import cut_changelog

        changelog = gate.ROOT / "CHANGELOG.md"
        original = changelog.read_text(encoding="utf-8")
        try:
            text = "## [Unreleased]\n\n### Added\n\n- item\n"
            changelog.write_text(text, encoding="utf-8")
            self.assertTrue(cut_changelog("0.9.9"))
            updated = changelog.read_text(encoding="utf-8")
            self.assertIn("## [0.9.9]", updated)
            self.assertIn("## [Unreleased]", updated)
        finally:
            changelog.write_text(original, encoding="utf-8")


class ReleaseIssueNotifyTest(unittest.TestCase):
    def test_build_comment_body_includes_marker(self) -> None:
        from release_issue_notify import NOTIFY_MARKER, build_comment_body

        body = build_comment_body(tag="v1.2.3", release_url="https://example/release")
        self.assertIn("v1.2.3", body)
        self.assertIn(NOTIFY_MARKER, body)

    def test_section_from_body(self) -> None:
        from release_issue_notify import section_from_body

        text = "## What was fixed\n\nhello\n\n## User impact\n\nworld"
        self.assertEqual(section_from_body("What was fixed", text), "hello")
        self.assertEqual(section_from_body("User impact", text), "world")


if __name__ == "__main__":
    unittest.main()
