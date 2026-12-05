import java.util.ArrayDeque;
import java.util.Deque;

class Solution {
    private boolean consecutive(char a, char b) {
        int diff = Math.abs(a - b);
        return diff == 1 || diff == 25;
    }

    public String resultingString(String s) {
        int n = s.length();
        if (n == 0) return "";

        int[] prv = new int[n];
        int[] nxt = new int[n];
        for (int i = 0; i < n; i++) {
            prv[i] = i - 1;
            nxt[i] = (i + 1 == n) ? -1 : i + 1;
        }

        boolean[] removed = new boolean[n];
        Deque<Integer> q = new ArrayDeque<>();
        for (int i = 0; i + 1 < n; i++) {
            if (consecutive(s.charAt(i), s.charAt(i + 1))) {
                q.addLast(i);
            }
        }

        while (!q.isEmpty()) {
            int i = q.pollFirst();
            if (i == -1) continue;
            int j = nxt[i];
            if (j == -1) continue;
            if (removed[i] || removed[j]) continue;

            removed[i] = true;
            removed[j] = true;
            int left = prv[i];
            int right = nxt[j];
            if (left != -1) nxt[left] = right;
            if (right != -1) prv[right] = left;

            if (left != -1 && right != -1 && consecutive(s.charAt(left), s.charAt(right))) {
                q.addLast(left);
            }
        }

        StringBuilder ans = new StringBuilder();
        for (int i = 0; i < n; i++) {
            if (!removed[i]) {
                ans.append(s.charAt(i));
            }
        }
        return ans.toString();
    }
}
