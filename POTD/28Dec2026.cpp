class Solution {
public:
    int minLights(vector<int>& lights) {
        int n = lights.size();
        vector<int> diff(n + 1, 0);
        for (int i = 0; i < n; i++) {
            if (lights[i] > 0) {
                diff[max(0, i - lights[i])]++;
                diff[min(n - 1, i + lights[i]) + 1]--;
            }
        }
        int ans = 0, cov = 0;
        for (int i = 0; i < n; i++) {
            cov += diff[i];
            if (cov == 0) {
                ans++;
                cov++;
                diff[min(n - 1, i + 2) + 1]--;
            }
        }
        return ans;
    }
};
